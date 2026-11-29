export default defineEventHandler((event) => {
  if (!['GET', 'PATCH', 'DELETE'].includes(getMethod(event))) {
    throw createError({ statusCode: 405 });
  }
  return forwardAuth(event, 'me');
});
