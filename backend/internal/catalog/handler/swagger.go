package handler

import (
	"aipath/backend/internal/catalog/dto"
	"aipath/backend/pkg/response"
)

var _ = dto.LocalizedSummaryPage{}

// listDomainsDocs documents the published domain list.
//
//	@Summary	List published domains
//	@Tags		Catalog
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.LocalizedSummaryPage}
//	@Router		/api/v1/domains [get]
func listDomainsDocs() { _ = response.SuccessRes{} }

// getDomainDocs documents one published domain.
//
//	@Summary	Get a published domain
//	@Tags		Catalog
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.LocalizedSummary}
//	@Router		/api/v1/domains/{id} [get]
func getDomainDocs() { _ = response.SuccessRes{} }

// listPathsDocs documents the published learning-path list.
//
//	@Summary	List published learning paths
//	@Tags		Catalog
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.PathPage}
//	@Router		/api/v1/learning-paths [get]
func listPathsDocs() { _ = response.SuccessRes{} }

// getPathDocs documents one published learning path.
//
//	@Summary	Get a published learning path
//	@Tags		Catalog
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.PathDetail}
//	@Router		/api/v1/learning-paths/{id} [get]
func getPathDocs() { _ = response.SuccessRes{} }

// listCoursesDocs documents the published course list.
//
//	@Summary	List published courses
//	@Tags		Catalog
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.CoursePage}
//	@Router		/api/v1/courses [get]
func listCoursesDocs() { _ = response.SuccessRes{} }

// getCourseDocs documents one published course and its lessons.
//
//	@Summary	Get a published course
//	@Tags		Catalog
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.CourseDetail}
//	@Router		/api/v1/courses/{id} [get]
func getCourseDocs() { _ = response.SuccessRes{} }

// getLessonDocs documents one public lesson.
//
//	@Summary	Get a published lesson
//	@Tags		Catalog
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.Lesson}
//	@Router		/api/v1/lessons/{id} [get]
func getLessonDocs() { _ = response.SuccessRes{} }

// listExamplesDocs documents the public example library.
//
//	@Summary	List published examples
//	@Tags		Catalog
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=dto.ExamplePage}
//	@Router		/api/v1/examples [get]
func listExamplesDocs() { _ = response.SuccessRes{} }
