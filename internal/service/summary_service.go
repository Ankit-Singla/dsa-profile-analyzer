package service

import (
	"encoding/json"

	"github.com/Ankit-Singla/dsa-profile-analyzer/internal/client"
	"github.com/Ankit-Singla/dsa-profile-analyzer/internal/model"
)

type SummaryService struct {
	client *client.LeetCodeClient
}

func NewSummaryService(c *client.LeetCodeClient) *SummaryService {
	return &SummaryService{
		client: c,
	}
}

func (s *SummaryService) GetRecentAcSubmissions(username string) (map[string]bool, error) {
	var recentAcSubmissions struct {
		Data struct {
			RecentAcSubmissionList []struct {
				TitleSlug string `json:"titleSlug"`
			} `json:"recentAcSubmissionList"`
		} `json:"data"`
	}

	respBody, err := s.client.GetRecentSubmissions(username)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(respBody, &recentAcSubmissions)
	if err != nil {
		return nil, err
	}

	recentAcSubmissionsMap := make(map[string]bool)
	for _, submission := range recentAcSubmissions.Data.RecentAcSubmissionList {
		recentAcSubmissionsMap[submission.TitleSlug] = true
	}

	return recentAcSubmissionsMap, nil
}

func (s *SummaryService) GetSummary(username string) (*model.UserSummary, error) {
	var userProfile struct {
		Data struct {
			MatchedUser struct {
				Username string `json:"username"`
				Profile  struct {
					Ranking int `json:"ranking"`
				} `json:"profile"`
				SubmitStats struct {
					AcSubmissionNum []submissionStat `json:"acSubmissionNum"`
				} `json:"submitStats"`
				TagProblemCounts struct {
					Advanced     []tagProblemCount `json:"advanced"`
					Intermediate []tagProblemCount `json:"intermediate"`
					Fundamental  []tagProblemCount `json:"fundamental"`
				} `json:"tagProblemCounts"`
			} `json:"matchedUser"`
		} `json:"data"`
	}

	respBody, err := s.client.GetUserSummary(username)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(respBody, &userProfile)
	if err != nil {
		return nil, err
	}

	tags := make([]model.TagsStats, 0)
	matchedUser := userProfile.Data.MatchedUser

	for _, tag := range matchedUser.TagProblemCounts.Fundamental {
		tags = append(tags, model.TagsStats{
			TagName: tag.TagName,
			TagSlug: tag.TagSlug,
			Solved:  tag.ProblemsSolved,
		})
	}
	for _, tag := range matchedUser.TagProblemCounts.Intermediate {
		tags = append(tags, model.TagsStats{
			TagName: tag.TagName,
			TagSlug: tag.TagSlug,
			Solved:  tag.ProblemsSolved,
		})
	}
	for _, tag := range matchedUser.TagProblemCounts.Advanced {
		tags = append(tags, model.TagsStats{
			TagName: tag.TagName,
			TagSlug: tag.TagSlug,
			Solved:  tag.ProblemsSolved,
		})
	}

	return &model.UserSummary{
		Username:     matchedUser.Username,
		Verified:     matchedUser.Profile.Ranking != -1,
		TotalSolved:  totalSolved(matchedUser.SubmitStats.AcSubmissionNum, "All"),
		EasySolved:   totalSolved(matchedUser.SubmitStats.AcSubmissionNum, "Easy"),
		MediumSolved: totalSolved(matchedUser.SubmitStats.AcSubmissionNum, "Medium"),
		HardSolved:   totalSolved(matchedUser.SubmitStats.AcSubmissionNum, "Hard"),
		Tags:         tags,
	}, nil
}

type submissionStat struct {
	Difficulty string `json:"difficulty"`
	Count      int    `json:"count"`
}

type tagProblemCount struct {
	TagName        string `json:"tagName"`
	TagSlug        string `json:"tagSlug"`
	ProblemsSolved int    `json:"problemsSolved"`
}

func totalSolved(stats []submissionStat, difficulty string) int {
	for _, stat := range stats {
		if stat.Difficulty == difficulty {
			return stat.Count
		}
	}
	return 0
}
