type H3Event = Parameters<Parameters<typeof defineEventHandler>[0]>[0];

const bodyLimit = 8192;
const allowedCookies = new Set([
  'aipath_access',
  'aipath_refresh',
  'aipath_csrf',
  '__Host-aipath_access',
  '__Secure-aipath_refresh',
  '__Host-aipath_csrf',
]);

async function boundedBody(event: H3Event): Promise<ArrayBuffer | undefined> {
  const stream = getRequestWebStream(event);
  if (!stream) {
    return undefined;
  }
  const reader = stream.getReader();
  const payload = new Uint8Array(bodyLimit);
  let used = 0;
  try {
    while (true) {
      const { value, done } = await reader.read();
      if (done) {
        return payload.slice(0, used).buffer;
      }
      if (!(value instanceof Uint8Array) || used + value.byteLength > bodyLimit) {
        await reader.cancel();
        throw createError({ statusCode: 413 });
      }
      payload.set(value, used);
      used += value.byteLength;
    }
  } finally {
    reader.releaseLock();
  }
}

export async function forwardAuth(event: H3Event, path: string) {
  const { authApiOrigin } = useRuntimeConfig(event);
  const target = new URL(`/api/v1/${path}`, authApiOrigin);
  target.search = getRequestURL(event).search;
  const method = getMethod(event);
  const headers = new Headers({ accept: 'application/json' });
  const cookies = (getRequestHeader(event, 'cookie') || '')
    .split(';')
    .map((cookie) => cookie.trim())
    .filter((cookie) => allowedCookies.has(cookie.split('=', 1)[0] || ''));
  if (cookies.length) {
    headers.set('cookie', cookies.join('; '));
  }
  for (const name of ['origin', 'referer', 'sec-fetch-site', 'x-csrf-token', 'content-type']) {
    const value = getRequestHeader(event, name);
    if (value) {
      headers.set(name, value);
    }
  }
  const body = method === 'GET' ? undefined : await boundedBody(event);
  setResponseHeader(event, 'Cache-Control', 'no-store');
  setResponseHeader(event, 'Referrer-Policy', 'no-referrer');

  let result: Response;
  try {
    result = await fetch(target, { method, headers, body, redirect: 'manual', signal: AbortSignal.timeout(18000) });
  } catch {
    throw createError({ statusCode: 502 });
  }

  const location = result.headers.get('location');
  if (location) {
    const local = location.startsWith('/') && !location.startsWith('//') && !location.includes('\\');
    if (!local) {
      throw createError({ statusCode: 502 });
    }
    setResponseHeader(event, 'Location', location);
  }
  for (const cookie of result.headers.getSetCookie()) {
    if (allowedCookies.has(cookie.split('=', 1)[0] || '')) {
      appendResponseHeader(event, 'Set-Cookie', cookie);
    }
  }
  const contentType = result.headers.get('content-type');
  if (contentType && !location) {
    setResponseHeader(event, 'Content-Type', contentType);
  }
  setResponseStatus(event, result.status);
  if (result.status === 204 || location || !result.body) {
    await result.body?.cancel();
    return null;
  }
  const payload = new Uint8Array(await result.arrayBuffer());
  if (result.ok && contentType?.includes('application/json')) {
    try {
      const decoded: unknown = JSON.parse(new TextDecoder().decode(payload));
      if (typeof decoded === 'object' && decoded !== null && 'data' in decoded && 'status_code' in decoded) {
        return decoded.data;
      }
    } catch {
      throw createError({ statusCode: 502 });
    }
  }
  return payload;
}
