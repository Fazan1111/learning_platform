const publicPath = /^(?:domains|learning-paths|courses)(?:\/[a-z0-9-]+)?$|^lessons\/[a-z0-9-]+$|^examples$/;
const privatePath = /^me\/(?:learning-paths|progress(?:\/[a-f0-9-]+)?|bookmarks)$/;

type BackendSuccess = { message: 'SUCCESS'; data: unknown; status_code: number };

function unwrapSuccess(value: unknown): unknown {
  if (typeof value === 'object' && value !== null && 'data' in value && 'status_code' in value) {
    return (value as BackendSuccess).data;
  }
  return value;
}

export default defineEventHandler(async (event) => {
  const path = getRouterParam(event, 'path') || '';
  if (privatePath.test(path)) {
    return forwardAuth(event, path);
  }
  if (!publicPath.test(path)) {
    throw createError({ statusCode: 404 });
  }

  setResponseHeader(event, 'Cache-Control', 'no-store');
  const { catalogApiOrigin } = useRuntimeConfig(event);
  const url = new URL(`/api/v1/${path}`, catalogApiOrigin);

  try {
    const result = await $fetch(url.href, {
      query: getQuery(event),
      timeout: 5000,
      retry: 0,
      redirect: 'error',
    });
    return unwrapSuccess(result);
  } catch (error: unknown) {
    const status = typeof error === 'object' && error !== null && 'statusCode' in error ? Number(error.statusCode) : 0;
    throw createError({ statusCode: [400, 404, 429, 503].includes(status) ? status : 502 });
  }
});
