package handler

import (
	"github.com/Ankit-Singla/dsa-profile-analyzer/internal/service"
	"github.com/gin-gonic/gin"
)

func GetSummary(summaryService *service.SummaryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")
		// Implementation for fetching user summary
		summary, err := summaryService.GetSummary(username)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to fetch user summary"})
			return
		}
		c.JSON(200, summary)
	}
}

func GetRecentAcSubmissions(summaryService *service.SummaryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := c.Param("username")
		recentAcSubmissions, err := summaryService.GetRecentAcSubmissions(username)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to fetch recent submissions"})
			return
		}
		c.JSON(200, gin.H{"recentAcSubmissions": recentAcSubmissions})
	}
}
