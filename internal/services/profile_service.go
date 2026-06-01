package services

import (
	"errors"
	"fmt"

	"github.com/AnkitSingla/dsa-profile-analyzer/internal/clients"
	"github.com/AnkitSingla/dsa-profile-analyzer/internal/models"
	"go.uber.org/zap"
)

type ProfileService struct {
	leetCodeClient *clients.LeetCodeClient
	logger         *zap.Logger
}

func NewProfileService(leetCodeClient *clients.LeetCodeClient, logger *zap.Logger) *ProfileService {
	return &ProfileService{
		leetCodeClient: leetCodeClient,
		logger:         logger,
	}
}

func (s *ProfileService) GetUserProfile(username string) (*models.UserProfile, error) {
	if username == "" {
		s.logger.Warn("empty username provided")
		return nil, errors.New("username cannot be empty")
	}

	profile, err := s.leetCodeClient.GetUserProfile(username)
	if err != nil {
		s.logger.Error("failed to get user profile", zap.String("username", username), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch profile for user %s: %w", username, err)
	}

	if profile == nil {
		s.logger.Warn("user profile not found", zap.String("username", username))
		return nil, errors.New("user profile not found")
	}

	s.logger.Info("successfully retrieved user profile", zap.String("username", username),
		zap.Int("ranking", profile.Ranking), zap.Int("totalAccepted", profile.TotalAccepted))
	return profile, nil
}

func (s *ProfileService) CheckProblemStatus(username, problemSlug string) (*models.ProblemStats, error) {
	if username == "" || problemSlug == "" {
		s.logger.Warn("invalid input for problem check", zap.String("username", username), zap.String("problem", problemSlug))
		return nil, errors.New("username and problem slug cannot be empty")
	}

	profile, err := s.leetCodeClient.GetUserProfile(username)
	if err != nil || profile == nil {
		s.logger.Error("failed to verify user exists", zap.String("username", username), zap.Error(err))
		return nil, fmt.Errorf("user %s not found", username)
	}

	stats, err := s.leetCodeClient.GetProblemStats(problemSlug)
	if err != nil {
		s.logger.Error("failed to get problem stats", zap.String("problem", problemSlug), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch problem %s: %w", problemSlug, err)
	}

	if stats == nil {
		s.logger.Warn("problem not found", zap.String("problem", problemSlug))
		return nil, errors.New("problem not found")
	}

	s.logger.Info("successfully retrieved problem stats", zap.String("username", username),
		zap.String("problem", problemSlug), zap.String("difficulty", stats.Difficulty))
	return stats, nil
}

func (s *ProfileService) CreateInterviewSet(req *models.InterviewSetRequest) (*models.InterviewSet, error) {
	if req.Title == "" || len(req.Problems) == 0 || req.Difficulty == "" {
		s.logger.Warn("invalid interview set request")
		return nil, errors.New("title, problems, and difficulty are required")
	}

	if req.Difficulty != "Easy" && req.Difficulty != "Medium" && req.Difficulty != "Hard" {
		s.logger.Warn("invalid difficulty level", zap.String("difficulty", req.Difficulty))
		return nil, errors.New("difficulty must be Easy, Medium, or Hard")
	}

	interviewSet := &models.InterviewSet{
		Title:       req.Title,
		Problems:    req.Problems,
		Difficulty:  req.Difficulty,
		Description: req.Description,
	}

	s.logger.Info("successfully created interview set", zap.String("title", req.Title),
		zap.Int("problemCount", len(req.Problems)))
	return interviewSet, nil
}

func (s *ProfileService) ValidateUserProfile(username string) (bool, error) {
	if username == "" {
		return false, errors.New("username cannot be empty")
	}

	profile, err := s.leetCodeClient.GetUserProfile(username)
	if err != nil {
		s.logger.Error("validation error", zap.String("username", username), zap.Error(err))
		return false, err
	}

	return profile != nil, nil
}
