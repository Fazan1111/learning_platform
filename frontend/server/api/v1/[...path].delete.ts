const privateDeletePath = /^me\/(?:learning-paths|bookmarks)\/[a-f0-9-]+$/;

export default defineEventHandler((event) => {
  const path = getRouterParam(event, 'path') || '';
  if (!privateDeletePath.test(path)) {
    throw createError({ statusCode: 404 });
  }
  return forwardAuth(event, path);
});
