package main

import (
	"github.com/Ankit-Singla/dsa-profile-analyzer/internal/client"
	"github.com/Ankit-Singla/dsa-profile-analyzer/internal/handler"
	"github.com/Ankit-Singla/dsa-profile-analyzer/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	client := client.NewLeetCodeClient()

	summaryService :=
		service.NewSummaryService(client)

	// interviewService :=
	// 	service.NewInterviewService(client)

	r.GET(
		"/health",
		handler.Health,
	)

	r.GET(
		"/users/:username/summary",
		handler.GetSummary(summaryService),
	)

	r.GET(
		"/users/:username/recent-ac-submissions",
		handler.GetRecentAcSubmissions(summaryService),
	)

	r.Run(":8080")
}
