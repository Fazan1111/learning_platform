const operations = new Map([
  ['csrf', 'GET'],
  ['firebase', 'POST'],
  ['register', 'POST'],
  ['verify-email', 'POST'],
  ['resend-verification', 'POST'],
  ['login', 'POST'],
  ['refresh', 'POST'],
  ['logout', 'POST'],
  ['reauth', 'POST'],
  ['forgot-password', 'POST'],
  ['reset-password', 'POST'],
]);

export default defineEventHandler((event) => {
  const operation = getRouterParam(event, 'operation') || '';
  if (operations.get(operation) !== getMethod(event)) {
    throw createError({ statusCode: 404 });
  }
  return forwardAuth(event, `auth/${operation}`);
});
