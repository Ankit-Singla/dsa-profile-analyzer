package model

type Problem struct {
	ID                 int    `json:"id"`
	TitleSlug          string `json:"titleSlug"`
	Title              string `json:"title"`
	Difficulty         string `json:"difficulty"`
	QuestionFrontendId string `json:"questionFrontendId"`
}
