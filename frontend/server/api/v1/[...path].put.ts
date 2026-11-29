const privateWritePath =
  /^me\/(?:learning-paths\/[a-f0-9-]+|progress\/[a-f0-9-]+\/(?:opened|completed)|bookmarks\/[a-f0-9-]+)$/;

export default defineEventHandler((event) => {
  const path = getRouterParam(event, 'path') || '';
  if (!privateWritePath.test(path)) {
    throw createError({ statusCode: 404 });
  }
  return forwardAuth(event, path);
});
