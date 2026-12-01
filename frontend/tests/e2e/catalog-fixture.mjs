import { createServer } from 'node:http';

const fixturePort = Number(process.env.PLAYWRIGHT_FIXTURE_PORT || '18080');

const labels = {
  en: 'A test lesson',
  km: 'មេរៀនសាកល្បង',
  ms: 'Pelajaran ujian',
  ar: 'درس اختباري',
};

const lessonId = '77813273-91e1-4a50-bf53-773fdf470007';
const courseId = '77813273-91e1-4a50-bf53-773fdf470005';
const moduleId = '77813273-91e1-4a50-bf53-773fdf470006';
const secondModuleId = '77813273-91e1-4a50-bf53-773fdf470010';
const csrfToken = 'e2e-csrf-token';
const profile = {
  id: '77813273-91e1-4a50-bf53-773fdf470009',
  email: 'learner@example.test',
  displayName: 'Fixture Learner',
  locale: 'en',
};
const lessonState = { opened: false, completedAt: null, bookmarked: false };

function sendJson(response, status, data) {
  response.writeHead(status, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' });
  response.end(JSON.stringify(data));
}

function sendError(response, status, code) {
  sendJson(response, status, { code, message: code, requestId: 'fixture-auth-request' });
}

async function readBody(request) {
  const chunks = [];
  for await (const chunk of request) {
    chunks.push(chunk);
  }
  return JSON.parse(Buffer.concat(chunks).toString('utf8') || '{}');
}

async function handleAuth(request, response, path) {
  const hasSession = (request.headers.cookie || '').split(';').some((cookie) => {
    return cookie.trim() === 'aipath_access=fixture-session';
  });

  if (request.method === 'GET' && path === '/api/v1/auth/csrf') {
    sendJson(response, 200, { csrfToken });
    return;
  }

  if (request.method === 'GET' && path === '/api/v1/me') {
    if (hasSession) {
      sendJson(response, 200, profile);
    } else {
      sendError(response, 401, 'UNAUTHENTICATED');
    }
    return;
  }

  if (request.method === 'GET' && path === `/api/v1/me/progress/${lessonId}`) {
    if (!hasSession) {
      sendError(response, 401, 'UNAUTHENTICATED');
      return;
    }
    sendJson(response, 200, {
      lessonId,
      firstOpenedAt: lessonState.opened ? new Date(0).toISOString() : null,
      lastOpenedAt: lessonState.opened ? new Date(0).toISOString() : null,
      completedAt: lessonState.completedAt,
      bookmarked: lessonState.bookmarked,
    });
    return;
  }

  if (request.headers['x-csrf-token'] !== csrfToken) {
    sendError(response, 403, 'CSRF_INVALID');
    return;
  }

  if (request.method === 'POST' && path === '/api/v1/auth/login') {
    const { email, password } = await readBody(request);
    if (email !== profile.email || password !== 'fixture-only-passphrase') {
      sendError(response, 401, 'INVALID_CREDENTIALS');
      return;
    }
    response.setHeader('Set-Cookie', 'aipath_access=fixture-session; Path=/; HttpOnly; SameSite=Lax');
    sendJson(response, 200, profile);
    return;
  }

  if (request.method === 'POST' && path === '/api/v1/auth/refresh') {
    if (hasSession) {
      sendJson(response, 200, profile);
    } else {
      sendError(response, 401, 'UNAUTHENTICATED');
    }
    return;
  }

  if (request.method === 'POST' && path === '/api/v1/auth/logout') {
    response.setHeader('Set-Cookie', 'aipath_access=; Path=/; HttpOnly; SameSite=Lax; Max-Age=0');
    response.writeHead(204, { 'Cache-Control': 'no-store' });
    response.end();
    return;
  }

  if (request.method === 'PUT' && path === `/api/v1/me/progress/${lessonId}/opened` && hasSession) {
    lessonState.opened = true;
    response.writeHead(204, { 'Cache-Control': 'no-store' });
    response.end();
    return;
  }

  if (request.method === 'PUT' && path === `/api/v1/me/progress/${lessonId}/completed` && hasSession) {
    lessonState.opened = true;
    lessonState.completedAt ||= new Date(0).toISOString();
    response.writeHead(204, { 'Cache-Control': 'no-store' });
    response.end();
    return;
  }

  if (path === `/api/v1/me/bookmarks/${lessonId}` && hasSession && ['PUT', 'DELETE'].includes(request.method)) {
    lessonState.bookmarked = request.method === 'PUT';
    response.writeHead(204, { 'Cache-Control': 'no-store' });
    response.end();
    return;
  }

  sendError(response, 404, 'NOT_FOUND');
}

createServer(async (request, response) => {
  const url = new URL(request.url || '/', `http://127.0.0.1:${fixturePort}`);
  if (
    url.pathname.startsWith('/api/v1/auth/') ||
    url.pathname === '/api/v1/me' ||
    url.pathname.startsWith('/api/v1/me/')
  ) {
    try {
      await handleAuth(request, response, url.pathname);
    } catch {
      sendError(response, 400, 'INVALID_INPUT');
    }
    return;
  }
  const resolvedLocale = url.searchParams.get('locale') || 'en';
  const summary = {
    id: lessonId,
    slug: 'test-lesson',
    title: labels[resolvedLocale] || labels.en,
    summary: 'Synthetic content',
    resolvedLocale,
    estimatedMinutes: 1,
    contentVersion: 1,
  };
  const paths = {
    '/health/live': { status: 'ok' },
    [`/api/v1/courses/${courseId}`]: {
      id: courseId,
      slug: 'public-course',
      title: 'Public course',
      summary: 'A course available without signing in',
      resolvedLocale,
      domainId: '77813273-91e1-4a50-bf53-773fdf470004',
      level: 'beginner',
      modules: [
        {
          id: moduleId,
          slug: 'public-module',
          title: 'Start here',
          summary: 'Public lessons from the backend',
          resolvedLocale,
          lessons: [summary],
        },
        {
          id: secondModuleId,
          slug: 'next-module',
          title: 'Build confidence',
          summary: 'Apply what you learned',
          resolvedLocale,
          lessons: [
            {
              ...summary,
              id: '77813273-91e1-4a50-bf53-773fdf470011',
              slug: 'practice-lesson',
              title: 'Practice lesson',
              estimatedMinutes: 8,
            },
          ],
        },
      ],
    },
    [`/api/v1/lessons/${lessonId}`]: {
      ...summary,
      courseId,
      moduleId,
      body: [
        '## Fixture heading',
        '',
        'A paragraph wrapped across',
        'two source lines.',
        '',
        '### Useful details',
        '',
        '- First point',
        '- Second point',
        '',
        '1. First step',
        '2. Second step',
        '',
        '<img src=placeholder>',
        '',
        '[Unsafe](javascript:example)',
      ].join('\n'),
      examples: [
        {
          id: '77813273-91e1-4a50-bf53-773fdf470008',
          lessonId,
          type: 'prompt',
          category: null,
          title: 'Synthetic prompt',
          body: 'Text to copy',
          resolvedLocale,
        },
      ],
      quizIds: [],
    },
  };

  response.setHeader('Content-Type', 'application/json');
  if (Object.hasOwn(paths, url.pathname)) {
    response.end(JSON.stringify(paths[url.pathname]));
    return;
  }
  response.statusCode = 404;
  response.end('{}');
}).listen(fixturePort, '127.0.0.1');
