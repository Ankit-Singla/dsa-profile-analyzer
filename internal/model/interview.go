package model

type InterviewRequest struct {
	Username string `json:"username"`

	Easy struct {
		Count int      `json:"count"`
		Tags  []string `json:"tags"`
	} `json:"easy"`

	Medium struct {
		Count int      `json:"count"`
		Tags  []string `json:"tags"`
	} `json:"medium"`

	Hard struct {
		Count int      `json:"count"`
		Tags  []string `json:"tags"`
	} `json:"hard"`
}

type InterviewResponse struct {
	Username string `json:"username"`

	Easy   []Problem `json:"easy"`
	Medium []Problem `json:"medium"`
	Hard   []Problem `json:"hard"`
}
