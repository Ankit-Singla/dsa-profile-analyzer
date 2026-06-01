package handlers

import (
	"net/http"

	"github.com/AnkitSingla/dsa-profile-analyzer/internal/models"
	"github.com/AnkitSingla/dsa-profile-analyzer/internal/services"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProfileHandler struct {
	service *services.ProfileService
	logger  *zap.Logger
}

func NewProfileHandler(service *services.ProfileService, logger *zap.Logger) *ProfileHandler {
	return &ProfileHandler{
		service: service,
		logger:  logger,
	}
}

func (h *ProfileHandler) HealthCheck(c *gin.Context) {
	response := models.HealthResponse{
		Status:  "healthy",
		Service: "dsa-profile-analyzer",
	}
	c.JSON(http.StatusOK, response)
	h.logger.Debug("health check called")
}

func (h *ProfileHandler) GetProfile(c *gin.Context) {
	username := c.Param("username")

	h.logger.Info("fetching profile", zap.String("username", username))

	profile, err := h.service.GetUserProfile(username)
	if err != nil {
		h.logger.Error("failed to get profile", zap.String("username", username), zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "PROFILE_NOT_FOUND",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (h *ProfileHandler) CheckProblem(c *gin.Context) {
	username := c.Param("username")
	problemSlug := c.Param("problemSlug")

	h.logger.Info("checking problem status", zap.String("username", username), zap.String("problem", problemSlug))

	stats, err := h.service.CheckProblemStatus(username, problemSlug)
	if err != nil {
		h.logger.Error("failed to check problem", zap.String("username", username),
			zap.String("problem", problemSlug), zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "PROBLEM_CHECK_FAILED",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *ProfileHandler) CreateInterviewSet(c *gin.Context) {
	var req models.InterviewSetRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "INVALID_REQUEST",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	h.logger.Info("creating interview set", zap.String("title", req.Title),
		zap.Int("problemCount", len(req.Problems)))

	interviewSet, err := h.service.CreateInterviewSet(&req)
	if err != nil {
		h.logger.Error("failed to create interview set", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "INTERVIEW_SET_CREATION_FAILED",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	c.JSON(http.StatusCreated, interviewSet)
}
