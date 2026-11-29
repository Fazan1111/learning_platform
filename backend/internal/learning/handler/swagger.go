package handler

import (
	"aipath/backend/internal/learning/dto"
	"aipath/backend/pkg/response"
)

var _ = dto.FollowedPathPage{}

// followedPathsDocs documents the learner's followed paths.
//
//	@Summary	List followed learning paths
//	@Tags		Learning
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.FollowedPathPage}
//	@Router		/api/v1/me/learning-paths [get]
func followedPathsDocs() { _ = response.SuccessRes{} }

// followPathDocs documents following a path.
//
//	@Summary	Follow a learning path
//	@Tags		Learning
//	@Accept		json
//	@Produce	json
//	@Param		request	body		object	false	"Optional empty body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/me/learning-paths/{id} [put]
func followPathDocs() { _ = response.SuccessRes{} }

// unfollowPathDocs documents unfollowing a path.
//
//	@Summary	Unfollow a learning path
//	@Tags		Learning
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes
//	@Router		/api/v1/me/learning-paths/{id} [delete]
func unfollowPathDocs() { _ = response.SuccessRes{} }

// progressDocs documents aggregate progress.
//
//	@Summary	Get learning progress
//	@Tags		Learning
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.ProgressSummary}
//	@Router		/api/v1/me/progress [get]
func progressDocs() { _ = response.SuccessRes{} }

// lessonStateDocs documents one lesson's learner state.
//
//	@Summary	Get lesson state
//	@Tags		Learning
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.LessonState}
//	@Router		/api/v1/me/progress/{lessonId} [get]
func lessonStateDocs() { _ = response.SuccessRes{} }

// openLessonDocs documents recording a lesson open.
//
//	@Summary	Record a lesson open
//	@Tags		Learning
//	@Accept		json
//	@Produce	json
//	@Param		request	body		object	false	"Optional empty body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/me/progress/{lessonId}/opened [put]
func openLessonDocs() { _ = response.SuccessRes{} }

// completeLessonDocs documents lesson completion.
//
//	@Summary	Complete a lesson
//	@Tags		Learning
//	@Accept		json
//	@Produce	json
//	@Param		request	body		object	false	"Optional empty body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/me/progress/{lessonId}/completed [put]
func completeLessonDocs() { _ = response.SuccessRes{} }

// bookmarksDocs documents bookmarks.
//
//	@Summary	List lesson bookmarks
//	@Tags		Learning
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.BookmarkPage}
//	@Router		/api/v1/me/bookmarks [get]
func bookmarksDocs() { _ = response.SuccessRes{} }

// addBookmarkDocs documents adding a bookmark.
//
//	@Summary	Add a lesson bookmark
//	@Tags		Learning
//	@Accept		json
//	@Produce	json
//	@Param		request	body		object	false	"Optional empty body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/me/bookmarks/{lessonId} [put]
func addBookmarkDocs() { _ = response.SuccessRes{} }

// removeBookmarkDocs documents removing a bookmark.
//
//	@Summary	Remove a lesson bookmark
//	@Tags		Learning
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes
//	@Router		/api/v1/me/bookmarks/{lessonId} [delete]
func removeBookmarkDocs() { _ = response.SuccessRes{} }
