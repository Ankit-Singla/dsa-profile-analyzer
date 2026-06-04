package service

import (
	"github.com/Ankit-Singla/dsa-profile-analyzer/internal/client"
)

type InterviewSetService struct {
	client *client.LeetCodeClient
}

func NewInterviewService(c *client.LeetCodeClient) *InterviewSetService {
	return &InterviewSetService{
		client: c,
	}
}

// func (s *InterviewSetService) Generate(
// 	req model.InterviewRequest,
// ) (*model.InterviewResponse, error) {
// 	recentSubmissions, err := s.client.GetRecentSubmissions(req.Username)
// 	if err != nil {
// 		return nil, err
// 	}
// 	recentSubmissions
// }
