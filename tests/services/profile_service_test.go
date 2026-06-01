package services

import (
	"errors"
	"testing"

	"github.com/AnkitSingla/dsa-profile-analyzer/internal/models"
	"go.uber.org/zap"
)

type mockLeetCodeClient struct {
	getProfileFunc      func(username string) (*models.UserProfile, error)
	getProblemStatsFunc func(problemSlug string) (*models.ProblemStats, error)
}

func (m *mockLeetCodeClient) GetUserProfile(username string) (*models.UserProfile, error) {
	return m.getProfileFunc(username)
}

func (m *mockLeetCodeClient) GetProblemStats(problemSlug string) (*models.ProblemStats, error) {
	return m.getProblemStatsFunc(problemSlug)
}

func TestGetUserProfile_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	mockClient := &mockLeetCodeClient{
		getProfileFunc: func(username string) (*models.UserProfile, error) {
			return &models.UserProfile{
				Username:       username,
				Ranking:        100,
				TotalAccepted:  50,
				EasyAccepted:   30,
				MediumAccepted: 15,
				HardAccepted:   5,
			}, nil
		},
	}

	service := NewProfileService(mockClient, logger)
	profile, err := service.GetUserProfile("testuser")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if profile == nil {
		t.Fatal("expected profile, got nil")
	}

	if profile.Username != "testuser" {
		t.Errorf("expected username testuser, got %s", profile.Username)
	}

	if profile.Ranking != 100 {
		t.Errorf("expected ranking 100, got %d", profile.Ranking)
	}
}

func TestGetUserProfile_EmptyUsername(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	mockClient := &mockLeetCodeClient{}
	service := NewProfileService(mockClient, logger)

	_, err := service.GetUserProfile("")

	if err == nil {
		t.Fatal("expected error for empty username, got nil")
	}
}

func TestGetUserProfile_ClientError(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	mockClient := &mockLeetCodeClient{
		getProfileFunc: func(username string) (*models.UserProfile, error) {
			return nil, errors.New("client error")
		},
	}

	service := NewProfileService(mockClient, logger)
	_, err := service.GetUserProfile("testuser")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCheckProblemStatus_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	mockClient := &mockLeetCodeClient{
		getProfileFunc: func(username string) (*models.UserProfile, error) {
			return &models.UserProfile{Username: username}, nil
		},
		getProblemStatsFunc: func(problemSlug string) (*models.ProblemStats, error) {
			return &models.ProblemStats{
				ProblemSlug:  problemSlug,
				ProblemTitle: "Two Sum",
				Difficulty:   "Easy",
				AcceptedRate: 0.47,
			}, nil
		},
	}

	service := NewProfileService(mockClient, logger)
	stats, err := service.CheckProblemStatus("testuser", "two-sum")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if stats.Difficulty != "Easy" {
		t.Errorf("expected difficulty Easy, got %s", stats.Difficulty)
	}
}

func TestCheckProblemStatus_InvalidInput(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	mockClient := &mockLeetCodeClient{}
	service := NewProfileService(mockClient, logger)

	_, err := service.CheckProblemStatus("", "problem")

	if err == nil {
		t.Fatal("expected error for empty username, got nil")
	}
}

func TestCreateInterviewSet_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	mockClient := &mockLeetCodeClient{}
	service := NewProfileService(mockClient, logger)

	req := &models.InterviewSetRequest{
		Title:      "Round 1",
		Problems:   []string{"two-sum", "add-two-numbers"},
		Difficulty: "Medium",
	}

	interviewSet, err := service.CreateInterviewSet(req)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if interviewSet.Title != "Round 1" {
		t.Errorf("expected title Round 1, got %s", interviewSet.Title)
	}

	if len(interviewSet.Problems) != 2 {
		t.Errorf("expected 2 problems, got %d", len(interviewSet.Problems))
	}
}

func TestCreateInterviewSet_InvalidDifficulty(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	mockClient := &mockLeetCodeClient{}
	service := NewProfileService(mockClient, logger)

	req := &models.InterviewSetRequest{
		Title:      "Round 1",
		Problems:   []string{"two-sum"},
		Difficulty: "InvalidLevel",
	}

	_, err := service.CreateInterviewSet(req)

	if err == nil {
		t.Fatal("expected error for invalid difficulty, got nil")
	}
}

func TestValidateUserProfile_Exists(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	mockClient := &mockLeetCodeClient{
		getProfileFunc: func(username string) (*models.UserProfile, error) {
			return &models.UserProfile{Username: username}, nil
		},
	}

	service := NewProfileService(mockClient, logger)
	exists, err := service.ValidateUserProfile("testuser")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !exists {
		t.Fatal("expected profile to exist")
	}
}
