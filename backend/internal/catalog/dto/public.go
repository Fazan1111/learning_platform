package dto

// LocalizedSummary is the common public representation of catalog nodes.
type LocalizedSummary struct {
	ID             string `json:"id"`
	Slug           string `json:"slug"`
	Title          string `json:"title"`
	Summary        string `json:"summary"`
	ResolvedLocale string `json:"resolvedLocale"`
}

type Path struct {
	LocalizedSummary
	DomainID string `json:"domainId"`
}

type Course struct {
	LocalizedSummary
	DomainID string `json:"domainId"`
	Level    string `json:"level"`
}

type LessonSummary struct {
	LocalizedSummary
	EstimatedMinutes int `json:"estimatedMinutes"`
	ContentVersion   int `json:"contentVersion"`
}

type Module struct {
	LocalizedSummary
	Lessons []LessonSummary `json:"lessons" gorm:"-"`
}

type PathDetail struct {
	Path
	Courses []Course `json:"courses"`
}

type CourseDetail struct {
	Course
	Modules []Module `json:"modules"`
}

type Lesson struct {
	LessonSummary
	ModuleID string    `json:"moduleId"`
	CourseID string    `json:"courseId"`
	Body     string    `json:"body"`
	Examples []Example `json:"examples" gorm:"-"`
	QuizIDs  []string  `json:"quizIds" gorm:"-"`
}

type Example struct {
	ID             string  `json:"id"`
	LessonID       string  `json:"lessonId"`
	Type           string  `json:"type"`
	Category       *string `json:"category"`
	Title          string  `json:"title"`
	Body           string  `json:"body"`
	ResolvedLocale string  `json:"resolvedLocale"`
}

type ListQuery struct {
	Locale   string
	Page     int
	Limit    int
	DomainID string
	PathID   string
	Level    string
	Type     string
	Category string
}

type Identifier struct {
	Value string
	IsID  bool
}

type Page[T any] struct {
	Items   []T  `json:"items"`
	Page    int  `json:"page"`
	Limit   int  `json:"limit"`
	HasMore bool `json:"hasMore"`
}

// LocalizedSummaryPage documents a paginated domain response.
type LocalizedSummaryPage struct {
	Items   []LocalizedSummary `json:"items"`
	Page    int                `json:"page"`
	Limit   int                `json:"limit"`
	HasMore bool               `json:"hasMore"`
}

// PathPage documents a paginated learning-path response.
type PathPage struct {
	Items   []Path `json:"items"`
	Page    int    `json:"page"`
	Limit   int    `json:"limit"`
	HasMore bool   `json:"hasMore"`
}

// CoursePage documents a paginated course response.
type CoursePage struct {
	Items   []Course `json:"items"`
	Page    int      `json:"page"`
	Limit   int      `json:"limit"`
	HasMore bool     `json:"hasMore"`
}

// ExamplePage documents a paginated example response.
type ExamplePage struct {
	Items   []Example `json:"items"`
	Page    int       `json:"page"`
	Limit   int       `json:"limit"`
	HasMore bool      `json:"hasMore"`
}
