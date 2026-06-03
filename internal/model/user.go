package model

type UserSummary struct {
	Username     string `json:"username"`
	Verified     bool   `json:"verified"`
	TotalSolved  int    `json:"totalSolved"`
	EasySolved   int    `json:"easySolved"`
	MediumSolved int    `json:"mediumSolved"`
	HardSolved   int    `json:"hardSolved"`

	Tags []TagsStats `json:"tags"`
}

type TagsStats struct {
	TagSlug string `json:"tagSlug"`
	TagName string `json:"tagName"`
	Solved  int    `json:"solved"`
}
