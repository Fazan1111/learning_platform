# Backend specification

## Architecture
The backend follows the module conventions used by the local `seller-ass-api`, while keeping dependency construction
explicit in the application entry point:
```text
backend/
  cmd/app/main.go
  cmd/migration/main.go
  cmd/seed/main.go
  config/
  internal/<module>/{dto,handler,model,repo,service}/
  pkg/{db,redis,response,utils}/
  routers/{api_route,<module>_routes}.go
  shared/{actor,base,middleware}/
  migrations/
  tests/integration/
```
Each module owns handler, service, repository, DTO, model and routes as appropriate. Handler parses/validates HTTP input; service enforces policies and transactions; repository handles persistence; DTOs prevent overposting. Inject dependencies explicitly; pass request context through DB/cache calls; avoid global mutable state. Use GORM models and run AutoMigrate through the reviewed migration command with the configured database role. Application startup does not change the schema.

`cmd/app/main.go` owns only process lifecycle and infrastructure connections. `routers/handlers.go` is the module
composition root and constructs repositories, services and handlers from explicit `ModuleDependencies`.
`routers/api_route.go` contains only top-level API composition. Each module's paths and route middleware live in its
own `routers/<module>_routes.go` file. Handlers expose endpoint methods but never construct repositories or register
their own routes. Shared request IDs, security headers, access logging and panic recovery live in `shared/middleware`.

Services follow the `seller-ass-api` boundary pattern: the exported service name is an interface containing the
module's use cases, while the implementation type is private (`AuthService` with `authService`, for example).
Handlers depend only on service interfaces. A service declares the narrow repository or cross-module interface it
needs, and composition supplies the concrete implementation. Repositories remain the only layer that executes GORM
or SQL. Constructors return the interface used by the caller, and compile-time assertions verify implementations.

### Naming conventions

- Names describe both the domain and responsibility: `PublicCatalogRepository`, `LearningStateService`,
  `AuthHandler`, and `ModuleDependencies` instead of ambiguous names such as `Public`, `State`, `Store`, or
  `Dependencies`.
- Constructors use `New<TypeName>`, for example `NewPublicCatalogRepository` and `NewLearningStateHandler`; avoid a
  bare `New` when the package contains or is likely to contain more than one constructed type.
- Repository query helpers start with an explicit action and result, such as `findOne`, `findPage`,
  `publishedLocalizedQuery`, `filterByIdentifier`, and `joinPreferredTranslation`. Do not use vague helpers such as
  `one`, `page`, `visible`, or `read`.
- Variables use domain names such as `listQuery`, `moduleHandlers`, `learningStateRepository`, and `identifier`.
  Conventional Go infrastructure names (`ctx`, `db`, `tx`, `id`, `err`) are allowed when their meaning is local and
  unambiguous.
- Boolean names read as conditions (`published`, `allowSlug`, `reauthRequired`), and collection names describe their
  contents (`moduleIDs`, `followedPaths`) rather than using generic names such as `data` or `values`.

## Data model
UUID primary keys, UTC timestamptz, foreign keys, constraints, explicit indexes. All personal records scoped by authenticated user ID, never by client-supplied owner ID.
| Table | Key fields / constraints |
|---|---|
| users | id, normalized_email unique, display_name, password_hash nullable, email_verified_at, locale, status, timestamps |
| auth_identities | user_id, provider, provider_subject; unique(provider, provider_subject) |
| sessions | user_id, refresh_token_hash unique, family_id, expires_at, revoked_at, replaced_by |
| auth_tokens | user_id, purpose, token_hash unique, expires_at, consumed_at |
| domains | id, slug unique, status, sort_order |
| learning_paths | id, domain_id FK, slug unique, status, sort_order |
| courses | id, domain_id FK, slug unique, status, sort_order |
| learning_path_courses | path_id FK, course_id FK, sort_order; unique(path_id, course_id), unique(path_id, sort_order) |
| user_learning_paths | user_id FK, path_id FK, followed_at; unique(user_id, path_id) |
| course_prerequisites | course_id FK, prerequisite_course_id FK; unique pair, no self-reference |
| modules | id, course_id, slug, sort_order, status; unique(course_id, slug) |
| lessons | id, module_id, slug, sort_order, status, estimated_minutes, content_version |
| content_translations | entity type/id or separate FK-backed tables, locale, title, summary, body; unique(entity, locale) |
| quizzes | id, lesson_id, status |
| quiz_versions | id, quiz_id, version, published_at; unique(quiz_id, version) |
| questions | id, quiz_version_id, type, sort_order |
| options | id, question_id, is_correct, sort_order |
| question_translations / option_translations | FK, locale, text, explanation where applicable; unique(FK, locale) |
| quiz_attempts | id, user_id, quiz_version_id, locale, status, started_at, submitted_at, score, total, idempotency_key |
| quiz_attempt_answers | attempt_id, question_id, selected_option_ids, is_correct; unique(attempt_id, question_id) |
| lesson_progress | user_id, lesson_id, first_opened_at, last_opened_at, completed_at; unique(user_id, lesson_id) |
| bookmarks | user_id, lesson_id, created_at; unique(user_id, lesson_id) |

Prefer separate translation tables with real FKs. Add indexes for published catalog order, user progress, attempts by user/version/date, session family/expiry. Enforce valid locale and status; use cascade for user-owned learning records and restrict deletion of referenced quiz versions. Store scores as integer correct/total; derive percentage. Use transactional submission, lock attempt row or atomic status transition, and unique constraints to prevent races. Multiple-choice grading requires exact set equality; reject invalid/duplicate options and questions, unanswered questions score zero. No negative scoring. Do not persist correct option flags in client-visible draft payloads.

## HTTP API v1
Base `/api/v1`; JSON, documented OpenAPI, bounded pagination (default 20/max 100). Public reads take `locale` (validated); stable response DTOs include resolved locale and content version. Successful JSON uses `{message,data,status_code}`. Errors use `{code,message,status_code,requestId}` with no stack traces. Use 400 invalid input, 401 missing auth, 403 forbidden/unverified, 404 missing or inaccessible owned resource, 409 conflicts, 429 limits.

Outside production, generated Swagger UI is available at `/docs/index.html`. Handler annotations are the documentation source; run `make swagger` from `backend/` to format them and regenerate `cmd/app/docs/docs.go`, `swagger.json`, and `swagger.yaml`. Build with `make build-noswagger` to omit Swagger UI assets from a production binary. Swagger annotations document successful `200` and `201` responses only. Use `201` only for an operation that actually creates and returns a resource. Success bodies use endpoint-specific DTOs inside the shared envelope, while JSON errors retain `{code,message,status_code,requestId}`.

Every POST, PUT, and PATCH operation declares one Swagger body parameter. Operations that decode JSON use the same exported request DTO at runtime and in their annotation, with representative field examples and enums. Commands whose contract intentionally has no fields document an optional empty object rather than inventing request properties.

| Method/path | Auth | Purpose |
|---|---|---|
| POST /auth/register | public | email/password, send verification |
| POST /auth/verify-email | public | consume verification token |
| POST /auth/resend-verification | public | generic response |
| POST /auth/login | public | verified email login |
| POST /auth/firebase | public/session | verify Firebase Google ID token, create/link/reauth session |
| POST /auth/refresh | cookie | rotate refresh token |
| POST /auth/logout | session | revoke current session |
| POST /auth/forgot-password | public | generic response |
| POST /auth/reset-password | public | consume reset token, revoke sessions |
| GET/PATCH/DELETE /me | learner | profile, preferences, deletion (reauth) |
| GET /domains | public | published domains |
| GET /domains/:id | public | domain metadata |
| GET /learning-paths | public | published paths; domain filter |
| GET /learning-paths/:id | public | ordered published courses |
| GET /courses | public | published catalog; domain/path/level filters |
| GET /me/learning-paths | learner | followed paths |
| PUT/DELETE /me/learning-paths/:id | learner | follow/unfollow |
| GET /courses/:id | public | course with ordered modules/lessons |
| GET /lessons/:id | public | localized lesson, quiz availability only |
| GET /me/progress | learner | aggregate and resume; courseId or pathId scope |
| PUT /me/progress/:lessonId/opened | learner | update last opened |
| PUT /me/progress/:lessonId/completed | learner | idempotent completion |
| GET /me/bookmarks | learner | list |
| PUT/DELETE /me/bookmarks/:lessonId | learner | add/remove |
| POST /quizzes/:id/attempts | learner | create attempt and return questions without keys |
| GET /me/quiz-attempts/:id | learner | resume or view submitted results |
| POST /me/quiz-attempts/:id/submit | learner | submit selected option IDs, return score/explanations |
| GET /me/quiz-attempts | learner | paginated history, optional quiz filter |

Submit contract: `{answers:[{questionId,optionIds:[]}]}`. Return `{attemptId,correctCount,totalCount,percentage,results:[...]}` after committed submission. Repeated submit returns stored result, never changes score; attempt creation accepts Idempotency-Key scoped to user/quiz. Quiz version and locale fixed at creation. All protected APIs require verified identity. Firebase ID tokens are accepted only by the authentication exchange and are never used as AIPath session tokens.

## Redis and performance
PostgreSQL authoritative. Cache only public published catalog/lesson DTOs using `aipath:v1:content:<locale>:<id>:<version>` with bounded TTL (initial 5 minutes) and publish invalidation. Never cache quiz keys or personalized responses in shared cache. Redis also provides atomic rate limiting; public read cache failure falls back to DB with timeouts; sensitive auth limit failure fails closed or uses explicitly tested bounded fallback. Configure connection pools, query deadlines, pagination, avoid N+1 queries, inspect EXPLAIN on hot queries. Limit request sizes and concurrency; graceful shutdown; readiness/liveness and structured logs. Benchmark before adding optimizations.

## Configuration
Environment-driven PostgreSQL host, port, username, database name, password, TLS and pool settings, Redis URL, session signing keys, Firebase project and web-app configuration, allowed origins, mail settings and public base URL. `.env.example` placeholders only. Local Docker Compose for Postgres/Redis; migrations and seed commands documented. No production secrets in repository. CI validates migrations from empty DB and upgrade path.

## Expansion invariants
Use explicit FK-backed translations for domains, paths, courses, modules and lessons. Add course level (beginner/intermediate/advanced) and unique module/lesson slugs scoped to parents. Catalog module owns domains, paths and course membership; learning owns lesson content; quiz owns immutable quiz versions; progress owns user learning records. Publish only if ancestor visibility and all locale/reference checks pass. Public APIs must not return draft descendants or unpublished ancestors, including direct ID access. Path progress counts distinct published lessons in published member courses, not duplicated path associations; completion remains unique per user/lesson. Unfollowing never deletes progress. Index path membership in both directions, course domain/status/order, module course/status/order, lesson module/status/order and progress user/lesson. Use set-based aggregate queries, no per-lesson database calls. See 07-scalability.md for cache generation, load and migration rules.
