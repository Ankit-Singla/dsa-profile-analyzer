package models

type UserProfile struct {
	Username      string
	RealName      string
	Avatar        string
	Ranking       int
	Reputation    int
	TotalAccepted int
	TotalSubmits  int
	TotalQuestions int
	EasyAccepted   int
	MediumAccepted int
	HardAccepted   int
	Languages      []string
	Skills         []string
}

type ProblemStats struct {
	ProblemSlug  string
	ProblemTitle string
	Difficulty   string
	Status       string
	AcceptedRate float64
	SubmitCount  int
	AcceptedCount int
}

type InterviewSet struct {
	Title      string
	Problems   []string
	Difficulty string
	Description string
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

type HealthResponse struct {
	Status string `json:"status"`
	Service string `json:"service"`
}

type ProfileCheckRequest struct {
	Username string `json:"username" binding:"required"`
}

type ProblemCheckRequest struct {
	Username    string `json:"username" binding:"required"`
	ProblemSlug string `json:"problem_slug" binding:"required"`
}

type InterviewSetRequest struct {
	Title      string   `json:"title" binding:"required"`
	Problems   []string `json:"problems" binding:"required"`
	Difficulty string   `json:"difficulty" binding:"required"`
	Description string  `json:"description"`
}
