// Wire shapes for the Phase 1 operations in contracts/openapi/v1.yaml.
export interface ApiSuccess<T> {
  message: 'SUCCESS';
  data: T;
  status_code: 200 | 201;
}

export interface ServiceReady {
  status: 'ready';
}

export interface ApiError {
  code: string;
  message: string;
  status_code: number;
  requestId: string;
}

export interface CatalogItem {
  id: string;
  slug: string;
  title: string;
  summary: string;
  resolvedLocale: string;
}

export interface LearningPath extends CatalogItem {
  domainId: string;
}

export interface Course extends CatalogItem {
  domainId: string;
  level: 'beginner' | 'intermediate' | 'advanced';
}

export interface LessonSummary extends CatalogItem {
  estimatedMinutes: number;
  contentVersion: number;
}

export interface ModuleSummary extends CatalogItem {
  lessons: LessonSummary[];
}

export interface LessonDetail extends LessonSummary {
  courseId: string;
  moduleId: string;
  body: string;
  examples: LessonExample[];
  quizIds: string[];
}

export interface LessonExample {
  id: string;
  lessonId: string;
  type: 'text' | 'prompt' | 'code' | 'sql' | 'command' | 'external_link';
  category: string | null;
  title: string;
  body: string;
  resolvedLocale: string;
}

export interface CatalogPage<T> {
  items: T[];
  page: number;
  limit: number;
  hasMore: boolean;
}

export interface LessonState {
  lessonId: string;
  firstOpenedAt: string | null;
  lastOpenedAt: string | null;
  completedAt: string | null;
  bookmarked: boolean;
}

export interface ProgressSummary {
  scopeType: 'course' | 'path';
  scopeId: string;
  completedCount: number;
  totalCount: number;
  percentage: number;
  resumeLessonId: string | null;
}

export interface FollowedPath extends LearningPath {
  followedAt: string;
}

export interface Bookmark {
  lessonId: string;
  courseId: string;
  slug: string;
  title: string;
  summary: string;
  resolvedLocale: string;
  createdAt: string;
}
