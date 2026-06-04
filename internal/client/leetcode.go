package client

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type LeetCodeClient struct {
	BaseURL string
}

func NewLeetCodeClient() *LeetCodeClient {
	return &LeetCodeClient{
		BaseURL: "https://leetcode.com/graphql",
	}
}

func (c *LeetCodeClient) execute(query string, variables map[string]interface{}, target interface{}) error {
	payload := map[string]interface{}{
		"query":     query,
		"variables": variables,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := http.Post(
		c.BaseURL,
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return json.NewDecoder(resp.Body).Decode(target)
}

func (c *LeetCodeClient) GetUserSummary(username string) ([]byte, error) {
	query := `query userProfile($username: String!) {
		matchedUser(username: $username) {
			username
			profile {
				ranking
			}
			submitStats {
				acSubmissionNum {
					difficulty
					count
				}
			}
			tagProblemCounts {
				advanced {
					tagName
					tagSlug
					problemsSolved
				}
				intermediate {
					tagName
					tagSlug
					problemsSolved
				}
				fundamental {
					tagName
					tagSlug
					problemsSolved
				}
			}
		}
	}`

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

	err := c.execute(query, map[string]interface{}{"username": username}, &userProfile)
	if err != nil {
		return nil, err
	}

	return json.Marshal(userProfile)
}

func (c *LeetCodeClient) GetRecentSubmissions(username string) ([]byte, error) {
	query := `query recentAcSubmissions($username: String!) {
		recentAcSubmissionList(username: $username) {
			title
			titleSlug
			timestamp
		}
	}`

	var recentAcSubmissions struct {
		Data struct {
			RecentAcSubmissionList []struct {
				TitleSlug string `json:"titleSlug"`
			} `json:"recentAcSubmissionList"`
		} `json:"data"`
	}

	err := c.execute(query, map[string]interface{}{"username": username}, &recentAcSubmissions)
	if err != nil {
		return nil, err
	}

	return json.Marshal(recentAcSubmissions)
}

// func (c *LeetCodeClient) GetQuestionsByTag(tagSlug string) ([]model.Problem, error) {
// 	query := `query tagQuestions($tagSlug: String!) {
// 		favoriteQuestionList(
// 			categorySlug: ""
// 			limit: 100
// 			filters: {
// 				tags: [$tagSlug]
// 			}
// 		) {
// 			questions {
// 				titleSlug
// 				difficulty
// 				acRate
// 				questionFrontendId
// 			}
// 		}
// 	}`

// 	var tagQuestions struct {
// 		Data struct {
// 			FavoriteQuestionList struct {
// 				Questions []struct {
// 					TitleSlug          string `json:"titleSlug"`
// 					Difficulty         string `json:"difficulty"`
// 					QuestionFrontendId string `json:"questionFrontendId"`
// 				} `json:"questions"`
// 			} `json:"favoriteQuestionList"`
// 		} `json:"data"`
// 	}

// 	err := c.execute(query, map[string]interface{}{"tagSlug": tagSlug}, &tagQuestions)
// 	if err != nil {
// 		return nil, err
// 	}

// 	problems := make([]model.Problem, 0)
// 	for _, question := range tagQuestions.Data.FavoriteQuestionList.Questions {
// 		problems = append(problems, model.Problem{
// 			TitleSlug:          question.TitleSlug,
// 			Difficulty:         question.Difficulty,
// 			QuestionFrontendId: question.QuestionFrontendId,
// 		})
// 	}

// 	return problems, nil
// }

type submissionStat struct {
	Difficulty string `json:"difficulty"`
	Count      int    `json:"count"`
}

type tagProblemCount struct {
	TagName        string `json:"tagName"`
	TagSlug        string `json:"tagSlug"`
	ProblemsSolved int    `json:"problemsSolved"`
}
