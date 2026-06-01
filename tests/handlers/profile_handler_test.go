package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AnkitSingla/dsa-profile-analyzer/internal/models"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type mockProfileService struct {
	getUserProfileFunc  func(username string) (*models.UserProfile, error)
	checkProblemFunc    func(username, problemSlug string) (*models.ProblemStats, error)
	createInterviewFunc func(req *models.InterviewSetRequest) (*models.InterviewSet, error)
}

func (m *mockProfileService) GetUserProfile(username string) (*models.UserProfile, error) {
	return m.getUserProfileFunc(username)
}

func (m *mockProfileService) CheckProblemStatus(username, problemSlug string) (*models.ProblemStats, error) {
	return m.checkProblemFunc(username, problemSlug)
}

func (m *mockProfileService) CreateInterviewSet(req *models.InterviewSetRequest) (*models.InterviewSet, error) {
	return m.createInterviewFunc(req)
}

func setupTestRouter(mockService *mockProfileService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	logger, _ := zap.NewDevelopment()
	handler := NewProfileHandler(mockService, logger)

	router.GET("/health", handler.HealthCheck)
	router.GET("/profile/:username", handler.GetProfile)
	router.GET("/problem-check/:username/:problemSlug", handler.CheckProblem)
	router.POST("/interview-set", handler.CreateInterviewSet)

	return router
}

func TestHealthCheck(t *testing.T) {
	mockService := &mockProfileService{}
	router := setupTestRouter(mockService)

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp models.HealthResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Status != "healthy" {
		t.Errorf("expected status healthy, got %s", resp.Status)
	}
}

func TestGetProfile_Success(t *testing.T) {
	mockService := &mockProfileService{
		getUserProfileFunc: func(username string) (*models.UserProfile, error) {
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

	router := setupTestRouter(mockService)
	req, _ := http.NewRequest("GET", "/profile/testuser", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var profile models.UserProfile
	json.Unmarshal(w.Body.Bytes(), &profile)

	if profile.Username != "testuser" {
		t.Errorf("expected username testuser, got %s", profile.Username)
	}
}

func TestGetProfile_NotFound(t *testing.T) {
	mockService := &mockProfileService{
		getUserProfileFunc: func(username string) (*models.UserProfile, error) {
			return nil, errors.New("user not found")
		},
	}

	router := setupTestRouter(mockService)
	req, _ := http.NewRequest("GET", "/profile/unknownuser", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}

	var errResp models.ErrorResponse
	json.Unmarshal(w.Body.Bytes(), &errResp)

	if errResp.Error != "PROFILE_NOT_FOUND" {
		t.Errorf("expected error code PROFILE_NOT_FOUND, got %s", errResp.Error)
	}
}

func TestCheckProblem_Success(t *testing.T) {
	mockService := &mockProfileService{
		checkProblemFunc: func(username, problemSlug string) (*models.ProblemStats, error) {
			return &models.ProblemStats{
				ProblemSlug:  problemSlug,
				ProblemTitle: "Two Sum",
				Difficulty:   "Easy",
				AcceptedRate: 0.47,
			}, nil
		},
	}

	router := setupTestRouter(mockService)
	req, _ := http.NewRequest("GET", "/problem-check/testuser/two-sum", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var stats models.ProblemStats
	json.Unmarshal(w.Body.Bytes(), &stats)

	if stats.Difficulty != "Easy" {
		t.Errorf("expected difficulty Easy, got %s", stats.Difficulty)
	}
}

func TestCreateInterviewSet_Success(t *testing.T) {
	mockService := &mockProfileService{
		createInterviewFunc: func(req *models.InterviewSetRequest) (*models.InterviewSet, error) {
			return &models.InterviewSet{
				Title:      req.Title,
				Problems:   req.Problems,
				Difficulty: req.Difficulty,
			}, nil
		},
	}

	router := setupTestRouter(mockService)

	payload := models.InterviewSetRequest{
		Title:      "Round 1",
		Problems:   []string{"two-sum", "add-two-numbers"},
		Difficulty: "Medium",
	}

	jsonPayload, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/interview-set", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", w.Code)
	}

	var interviewSet models.InterviewSet
	json.Unmarshal(w.Body.Bytes(), &interviewSet)

	if interviewSet.Title != "Round 1" {
		t.Errorf("expected title Round 1, got %s", interviewSet.Title)
	}
}

func TestCreateInterviewSet_InvalidRequest(t *testing.T) {
	mockService := &mockProfileService{}
	router := setupTestRouter(mockService)

	payload := `{"title": "Round 1"}`
	req, _ := http.NewRequest("POST", "/interview-set", bytes.NewBuffer([]byte(payload)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}
