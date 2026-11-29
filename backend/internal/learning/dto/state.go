package dto

import "time"

type LessonState struct {
	LessonID      string     `json:"lessonId"`
	FirstOpenedAt *time.Time `json:"firstOpenedAt"`
	LastOpenedAt  *time.Time `json:"lastOpenedAt"`
	CompletedAt   *time.Time `json:"completedAt"`
	Bookmarked    bool       `json:"bookmarked"`
}

type ProgressSummary struct {
	ScopeType      string  `json:"scopeType"`
	ScopeID        string  `json:"scopeId"`
	CompletedCount int64   `json:"completedCount"`
	TotalCount     int64   `json:"totalCount"`
	Percentage     int     `json:"percentage"`
	ResumeLessonID *string `json:"resumeLessonId"`
}

type FollowedPath struct {
	ID             string    `json:"id"`
	Slug           string    `json:"slug"`
	DomainID       string    `json:"domainId"`
	Title          string    `json:"title"`
	Summary        string    `json:"summary"`
	ResolvedLocale string    `json:"resolvedLocale"`
	FollowedAt     time.Time `json:"followedAt"`
}

type Bookmark struct {
	LessonID       string    `json:"lessonId"`
	CourseID       string    `json:"courseId"`
	Slug           string    `json:"slug"`
	Title          string    `json:"title"`
	Summary        string    `json:"summary"`
	ResolvedLocale string    `json:"resolvedLocale"`
	CreatedAt      time.Time `json:"createdAt"`
}

type Page[T any] struct {
	Items   []T  `json:"items"`
	Page    int  `json:"page"`
	Limit   int  `json:"limit"`
	HasMore bool `json:"hasMore"`
}

// FollowedPathPage documents a paginated followed-path response.
type FollowedPathPage struct {
	Items   []FollowedPath `json:"items"`
	Page    int            `json:"page"`
	Limit   int            `json:"limit"`
	HasMore bool           `json:"hasMore"`
}

// BookmarkPage documents a paginated bookmark response.
type BookmarkPage struct {
	Items   []Bookmark `json:"items"`
	Page    int        `json:"page"`
	Limit   int        `json:"limit"`
	HasMore bool       `json:"hasMore"`
}
