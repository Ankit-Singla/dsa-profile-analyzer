package clients

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/AnkitSingla/dsa-profile-analyzer/internal/models"
	"go.uber.org/zap"
)

type LeetCodeClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *zap.Logger
}

func NewLeetCodeClient(baseURL string, logger *zap.Logger) *LeetCodeClient {
	return &LeetCodeClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}
}

type graphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables"`
}

type graphQLResponse struct {
	Data  json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

type userProfileData struct {
	UserProfile struct {
		Username        string `json:"username"`
		RealName        string `json:"realName"`
		Avatar          string `json:"avatar"`
		Ranking         int    `json:"ranking"`
		Reputation      int    `json:"reputation"`
		TotalAccepted   int    `json:"totalAccepted"`
		TotalSubmits    int    `json:"totalSubmit"`
		TotalQuestions  int    `json:"totalQuestions"`
	} `json:"userProfile"`
	UserProblemsSolvedBeatsStats []struct {
		Difficulty string `json:"difficulty"`
		Count      int    `json:"count"`
		Percentage float64 `json:"percentage"`
	} `json:"userProblemsSolvedBeatsStats"`
}

type problemDetailData struct {
	Question struct {
		QuestionId      string `json:"questionId"`
		QuestionTitle   string `json:"questionTitle"`
		QuestionTitleSlug string `json:"questionTitleSlug"`
		Difficulty      string `json:"difficulty"`
		AcceptanceRate  float64 `json:"acRate"`
		Stats           string `json:"stats"`
	} `json:"question"`
}

func (c *LeetCodeClient) GetUserProfile(username string) (*models.UserProfile, error) {
	query := `{
		userProfile(username: "` + username + `") {
			username
			realName
			avatar
			ranking
			reputation
			totalAccepted
			totalSubmit
			totalQuestions
		}
		userProblemsSolvedBeatsStats(username: "` + username + `") {
			difficulty
			count
			percentage
		}
	}`

	resp, err := c.executeGraphQL(query, nil)
	if err != nil {
		c.logger.Error("failed to fetch user profile", zap.String("username", username), zap.Error(err))
		return nil, err
	}

	var data userProfileData
	if err := json.Unmarshal(resp, &data); err != nil {
		c.logger.Error("failed to unmarshal user profile", zap.Error(err))
		return nil, fmt.Errorf("failed to parse user profile: %w", err)
	}

	profile := &models.UserProfile{
		Username:       data.UserProfile.Username,
		RealName:       data.UserProfile.RealName,
		Avatar:         data.UserProfile.Avatar,
		Ranking:        data.UserProfile.Ranking,
		Reputation:     data.UserProfile.Reputation,
		TotalAccepted:  data.UserProfile.TotalAccepted,
		TotalSubmits:   data.UserProfile.TotalSubmits,
		TotalQuestions: data.UserProfile.TotalQuestions,
	}

	for _, stat := range data.UserProblemsSolvedBeatsStats {
		switch stat.Difficulty {
		case "Easy":
			profile.EasyAccepted = stat.Count
		case "Medium":
			profile.MediumAccepted = stat.Count
		case "Hard":
			profile.HardAccepted = stat.Count
		}
	}

	c.logger.Info("successfully fetched user profile", zap.String("username", username))
	return profile, nil
}

func (c *LeetCodeClient) GetProblemStats(problemSlug string) (*models.ProblemStats, error) {
	query := `{
		question(titleSlug: "` + problemSlug + `") {
			questionId
			questionTitle
			questionTitleSlug
			difficulty
			acRate
			stats
		}
	}`

	resp, err := c.executeGraphQL(query, nil)
	if err != nil {
		c.logger.Error("failed to fetch problem stats", zap.String("problem", problemSlug), zap.Error(err))
		return nil, err
	}

	var data problemDetailData
	if err := json.Unmarshal(resp, &data); err != nil {
		c.logger.Error("failed to unmarshal problem stats", zap.Error(err))
		return nil, fmt.Errorf("failed to parse problem stats: %w", err)
	}

	problemStats := &models.ProblemStats{
		ProblemSlug:  data.Question.QuestionTitleSlug,
		ProblemTitle: data.Question.QuestionTitle,
		Difficulty:   data.Question.Difficulty,
		AcceptedRate: data.Question.AcceptanceRate,
	}

	c.logger.Info("successfully fetched problem stats", zap.String("problem", problemSlug))
	return problemStats, nil
}

func (c *LeetCodeClient) executeGraphQL(query string, variables map[string]interface{}) (json.RawMessage, error) {
	payload := graphQLRequest{
		Query:     query,
		Variables: variables,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", c.baseURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "DSA-Profile-Analyzer/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var graphResp graphQLResponse
	if err := json.Unmarshal(body, &graphResp); err != nil {
		return nil, err
	}

	if len(graphResp.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", graphResp.Errors[0].Message)
	}

	return graphResp.Data, nil
}

func (c *LeetCodeClient) CheckUserProblem(username, problemSlug string) (bool, error) {
	profile, err := c.GetUserProfile(username)
	if err != nil {
		return false, err
	}

	if profile == nil {
		return false, fmt.Errorf("user profile not found")
	}

	stats, err := c.GetProblemStats(problemSlug)
	if err != nil {
		return false, err
	}

	if stats == nil {
		return false, fmt.Errorf("problem not found")
	}

	c.logger.Info("checked user problem", zap.String("username", username), zap.String("problem", problemSlug))
	return true, nil
}
