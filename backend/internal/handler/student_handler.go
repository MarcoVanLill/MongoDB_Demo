package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/marcovanlill/mongodb-demo/backend/internal/domain"
	"github.com/marcovanlill/mongodb-demo/backend/internal/usecase"
)

type StudentHandler struct {
	studentUsecase usecase.StudentUsecase
}

type studentPayload struct {
	StudentNumber string `json:"studentNumber" binding:"required"`
	FirstName     string `json:"firstName" binding:"required"`
	LastName      string `json:"lastName" binding:"required"`
	Email         string `json:"email" binding:"required,email"`
	Course        string `json:"course" binding:"required"`
	YearLevel     int    `json:"yearLevel" binding:"required,min=1"`
}

type apiResponse struct {
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func NewStudentHandler(studentUsecase usecase.StudentUsecase) *StudentHandler {
	return &StudentHandler{studentUsecase: studentUsecase}
}

func (h *StudentHandler) Register(api *gin.RouterGroup) {
	// All student CRUD routes live under one versioned route group.
	students := api.Group("/students")
	students.POST("", h.CreateStudent)
	students.GET("", h.ListStudents)
	students.GET("/:id", h.GetStudentByID)
	students.PUT("/:id", h.UpdateStudent)
	students.DELETE("/:id", h.DeleteStudent)
}

func (h *StudentHandler) CreateStudent(c *gin.Context) {
	var payload studentPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, apiResponse{Message: "invalid request payload"})
		return
	}

	// The handler stops at transport concerns and hands business work to the use case.
	student, err := h.studentUsecase.CreateStudent(c.Request.Context(), usecase.StudentInput{
		StudentNumber: payload.StudentNumber,
		FirstName:     payload.FirstName,
		LastName:      payload.LastName,
		Email:         payload.Email,
		Course:        payload.Course,
		YearLevel:     payload.YearLevel,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, apiResponse{
		Message: "student created successfully",
		Data:    student,
	})
}

func (h *StudentHandler) ListStudents(c *gin.Context) {
	students, err := h.studentUsecase.ListStudents(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, apiResponse{Data: students})
}

func (h *StudentHandler) GetStudentByID(c *gin.Context) {
	student, err := h.studentUsecase.GetStudentByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, apiResponse{Data: student})
}

func (h *StudentHandler) UpdateStudent(c *gin.Context) {
	var payload studentPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, apiResponse{Message: "invalid request payload"})
		return
	}

	// Updating follows the same flow as create, but targets an existing MongoDB document by id.
	student, err := h.studentUsecase.UpdateStudent(c.Request.Context(), c.Param("id"), usecase.StudentInput{
		StudentNumber: payload.StudentNumber,
		FirstName:     payload.FirstName,
		LastName:      payload.LastName,
		Email:         payload.Email,
		Course:        payload.Course,
		YearLevel:     payload.YearLevel,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, apiResponse{
		Message: "student updated successfully",
		Data:    student,
	})
}

func (h *StudentHandler) DeleteStudent(c *gin.Context) {
	if err := h.studentUsecase.DeleteStudent(c.Request.Context(), c.Param("id")); err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, apiResponse{Message: "student deleted successfully"})
}

func (h *StudentHandler) handleError(c *gin.Context, err error) {
	// Map domain errors to HTTP status codes so the frontend gets predictable responses.
	switch {
	case errors.Is(err, domain.ErrInvalidStudentID), errors.Is(err, domain.ErrInvalidStudentData):
		c.JSON(http.StatusBadRequest, apiResponse{Message: err.Error()})
	case errors.Is(err, domain.ErrStudentNotFound):
		c.JSON(http.StatusNotFound, apiResponse{Message: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, apiResponse{Message: "internal server error"})
	}
}
