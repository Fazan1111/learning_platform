package model

import (
	"time"

	"aipath/backend/shared/base"
)

// The catalog models are the source of truth for the migration command.

type Domain struct {
	base.Model

	Slug      string `gorm:"not null;check:,slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$';unique"`
	Status    string `gorm:"not null;check:,status IN('draft','published','archived')"`
	SortOrder int    `gorm:"type:integer;not null;check:,sort_order >= 0"`
}

type LearningPath struct {
	base.Model

	DomainID  string `gorm:"type:uuid;not null"`
	Slug      string `gorm:"not null;check:,slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$';unique"`
	Status    string `gorm:"not null;check:,status IN('draft','published','archived')"`
	SortOrder int    `gorm:"type:integer;not null;check:,sort_order >= 0"`
	Domain    Domain `gorm:"foreignKey:DomainID;references:ID;constraint:learning_paths_domain_id_fkey,"`
}

type Course struct {
	base.Model

	DomainID  string `gorm:"type:uuid;not null"`
	Slug      string `gorm:"not null;check:,slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$';unique"`
	Status    string `gorm:"not null;check:,status IN('draft','published','archived')"`
	SortOrder int    `gorm:"type:integer;not null;check:,sort_order >= 0"`
	Level     string `gorm:"not null;check:courses_level_check,level IN ('beginner', 'intermediate', 'advanced')"`
	Domain    Domain `gorm:"foreignKey:DomainID;references:ID;constraint:courses_domain_id_fkey,"`
}

type Module struct {
	base.Model

	CourseID  string `gorm:"type:uuid;not null;uniqueIndex:modules_slug_key"`
	Slug      string `gorm:"not null;check:,slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$';uniqueIndex:modules_slug_key,priority:20"`
	Status    string `gorm:"not null;check:,status IN('draft','published','archived')"`
	SortOrder int    `gorm:"type:integer;not null;check:,sort_order >= 0"`
	Course    Course `gorm:"foreignKey:CourseID;references:ID;constraint:modules_course_id_fkey,"`
}

type Lesson struct {
	base.Model

	ModuleID  string `gorm:"type:uuid;not null;uniqueIndex:lesson_slug_key,priority:1"`
	Slug      string `gorm:"not null;check:,slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$';uniqueIndex:lesson_slug_key"`
	Status    string `gorm:"not null;check:,status IN('draft','published','archived')"`
	SortOrder int    `gorm:"type:integer;not null;check:,sort_order >= 0"`

	EstimatedMinutes int        `gorm:"type:integer;not null;check:,estimated_minutes > 0"`
	ContentVersion   int        `gorm:"type:integer;not null;check:lessons_content_version_check,content_version > 0"`
	ReviewedAt       *time.Time `gorm:"type:timestamptz"`
	Module           Module     `gorm:"foreignKey:ModuleID;references:ID;constraint:lessons_module_id_fkey,"`
}

type LearningPathCourse struct {
	PathID    string       `gorm:"type:uuid;primaryKey;index:learning_path_courses_course,priority:20"`
	CourseID  string       `gorm:"type:uuid;primaryKey;index:learning_path_courses_course"`
	SortOrder int          `gorm:"type:integer;not null;check:,sort_order >= 0"`
	Path      LearningPath `gorm:"foreignKey:PathID;references:ID;constraint:learning_path_courses_path_id_fkey,"`
	Course    Course       `gorm:"foreignKey:CourseID;references:ID;constraint:learning_path_courses_course_id_fkey,"`
}

type CoursePrerequisite struct {
	CourseID             string `gorm:"type:uuid;primaryKey"`
	PrerequisiteCourseID string `gorm:"type:uuid;primaryKey;index:course_prereq;check:,course_id<>prerequisite_course_id"`
	Course               Course `gorm:"foreignKey:CourseID;references:ID;constraint:course_prerequisites_course_id_fkey,"`
	Prerequisite         Course `gorm:"foreignKey:PrerequisiteCourseID;references:ID;constraint:course_prereq_fk,"`
}

type LessonPrerequisite struct {
	LessonID             string `gorm:"type:uuid;primaryKey"`
	PrerequisiteLessonID string `gorm:"type:uuid;primaryKey;index:lesson_prereq;check:,lesson_id<>prerequisite_lesson_id"`
	Lesson               Lesson `gorm:"foreignKey:LessonID;references:ID;constraint:lesson_prerequisites_lesson_id_fkey,"`
	Prerequisite         Lesson `gorm:"foreignKey:PrerequisiteLessonID;references:ID;constraint:lesson_prereq_fk,"`
}

type LessonExample struct {
	base.Model

	LessonID  string `gorm:"type:uuid;not null"`
	Type      string `gorm:"not null;check:,type IN ('text', 'prompt', 'code', 'sql', 'command', 'external_link')"`
	Status    string `gorm:"not null;default:published;check:,status IN ('published', 'archived')"`
	Category  *string
	SortOrder int    `gorm:"type:integer;not null;check:,sort_order >= 0"`
	Lesson    Lesson `gorm:"foreignKey:LessonID;references:ID;constraint:lesson_examples_lesson_id_fkey,"`
}

type DomainTranslation struct {
	DomainID string `gorm:"type:uuid;primaryKey"`
	Locale   string `gorm:"primaryKey;check:domain_translations_locale_check,locale IN ('en', 'km', 'ms', 'ar')"`
	Title    string `gorm:"not null"`
	Summary  string `gorm:"not null"`
	Domain   Domain `gorm:"foreignKey:DomainID;references:ID;constraint:domain_translations_domain_id_fkey,"`
}

type LearningPathTranslation struct {
	PathID       string       `gorm:"type:uuid;primaryKey"`
	Locale       string       `gorm:"primaryKey;check:,locale IN ('en', 'km', 'ms', 'ar')"`
	Title        string       `gorm:"not null"`
	Summary      string       `gorm:"not null"`
	LearningPath LearningPath `gorm:"foreignKey:PathID;references:ID;constraint:learning_path_translations_path_id_fkey,"`
}

type CourseTranslation struct {
	CourseID string `gorm:"type:uuid;primaryKey"`
	Locale   string `gorm:"primaryKey;check:course_translations_locale_check,locale IN ('en', 'km', 'ms', 'ar')"`
	Title    string `gorm:"not null"`
	Summary  string `gorm:"not null"`
	Course   Course `gorm:"foreignKey:CourseID;references:ID;constraint:course_translations_course_id_fkey,"`
}

type ModuleTranslation struct {
	ModuleID string `gorm:"type:uuid;primaryKey"`
	Locale   string `gorm:"primaryKey;check:module_translations_locale_check,locale IN ('en', 'km', 'ms', 'ar')"`
	Title    string `gorm:"not null"`
	Summary  string `gorm:"not null"`
	Module   Module `gorm:"foreignKey:ModuleID;references:ID;constraint:module_translations_module_id_fkey,"`
}

type LessonTranslation struct {
	LessonID string `gorm:"type:uuid;primaryKey"`
	Locale   string `gorm:"primaryKey;check:lesson_translations_locale_check,locale IN ('en', 'km', 'ms', 'ar')"`
	Title    string `gorm:"not null"`
	Summary  string `gorm:"not null"`
	Body     string `gorm:"not null"`
	Lesson   Lesson `gorm:"foreignKey:LessonID;references:ID;constraint:lesson_translations_lesson_id_fkey,"`
}

type LessonExampleTranslation struct {
	LessonExampleID string        `gorm:"type:uuid;primaryKey"`
	Locale          string        `gorm:"primaryKey;check:,locale IN ('en', 'km', 'ms', 'ar')"`
	Title           string        `gorm:"not null"`
	Body            string        `gorm:"not null"`
	LessonExample   LessonExample `gorm:"foreignKey:LessonExampleID;references:ID;constraint:example_translation_fk,"`
}

type DomainSlugAlias struct {
	Slug     string `gorm:"primaryKey;check:domain_slug_aliases_slug_check,slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'"`
	DomainID string `gorm:"type:uuid;not null"`
	Domain   Domain `gorm:"foreignKey:DomainID;references:ID;constraint:domain_slug_aliases_domain_id_fkey,"`
}

type LearningPathSlugAlias struct {
	Slug         string       `gorm:"primaryKey;check:,slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'"`
	PathID       string       `gorm:"type:uuid;not null"`
	LearningPath LearningPath `gorm:"foreignKey:PathID;references:ID;constraint:learning_path_slug_aliases_path_id_fkey,"`
}

type CourseSlugAlias struct {
	Slug     string `gorm:"primaryKey;check:course_slug_aliases_slug_check,slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'"`
	CourseID string `gorm:"type:uuid;not null"`
	Course   Course `gorm:"foreignKey:CourseID;references:ID;constraint:course_slug_aliases_course_id_fkey,"`
}

type CatalogGeneration struct {
	Singleton  bool  `gorm:"primaryKey;default:true;check:catalog_generation_singleton_check,singleton"`
	Generation int64 `gorm:"not null;check:catalog_generation_generation_check,generation > 0"`
}

func (CatalogGeneration) TableName() string {
	return "catalog_generation"
}
