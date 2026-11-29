package model

import (
	"time"

	authmodel "aipath/backend/internal/auth/model"
	catalogmodel "aipath/backend/internal/catalog/model"
)

type UserLearningPath struct {
	UserID     string                    `gorm:"type:uuid;primaryKey;index:user_paths_recent,priority:1"`
	PathID     string                    `gorm:"type:uuid;primaryKey;index"`
	FollowedAt time.Time                 `gorm:"type:timestamptz;not null;autoCreateTime;index:user_paths_recent,priority:2"`
	User       authmodel.User            `gorm:"foreignKey:UserID;constraint:user_learning_paths_user_fk,OnDelete:CASCADE"`
	Path       catalogmodel.LearningPath `gorm:"foreignKey:PathID;constraint:user_learning_paths_path_fk,OnDelete:CASCADE"`
}

type LessonProgress struct {
	UserID        string              `gorm:"type:uuid;primaryKey;index:lesson_progress_user_last,priority:1"`
	LessonID      string              `gorm:"type:uuid;primaryKey;index"`
	FirstOpenedAt time.Time           `gorm:"type:timestamptz;not null"`
	LastOpenedAt  time.Time           `gorm:"type:timestamptz;not null;index:lesson_progress_user_last,priority:2"`
	CompletedAt   *time.Time          `gorm:"type:timestamptz;index"`
	User          authmodel.User      `gorm:"foreignKey:UserID;constraint:lesson_progress_user_fk,OnDelete:CASCADE"`
	Lesson        catalogmodel.Lesson `gorm:"foreignKey:LessonID;constraint:lesson_progress_lesson_fk,OnDelete:CASCADE"`
}

type Bookmark struct {
	UserID    string              `gorm:"type:uuid;primaryKey;index:bookmarks_user_recent,priority:1"`
	LessonID  string              `gorm:"type:uuid;primaryKey;index"`
	CreatedAt time.Time           `gorm:"type:timestamptz;not null;autoCreateTime;index:bookmarks_user_recent,priority:2"`
	User      authmodel.User      `gorm:"foreignKey:UserID;constraint:bookmarks_user_fk,OnDelete:CASCADE"`
	Lesson    catalogmodel.Lesson `gorm:"foreignKey:LessonID;constraint:bookmarks_lesson_fk,OnDelete:CASCADE"`
}
