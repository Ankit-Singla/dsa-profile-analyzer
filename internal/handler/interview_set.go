package handler

// func GenerateInterviewSet(interviewService *service.InterviewSetService) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		var req struct {
// 			Username string `json:"username"`
// 		}
// 		if err := c.ShouldBindJSON(&req); err != nil {
// 			c.JSON(400, gin.H{"error": "Invalid request"})
// 			return
// 		}
// 		recentAcSubmissions, err := interviewService.GetRecentAcSubmissions(req.Username)
// 		if err != nil {
// 			c.JSON(500, gin.H{"error": "Failed to fetch recent submissions"})
// 			return
// 		}
// 		c.JSON(200, gin.H{"recentAcSubmissions": recentAcSubmissions})
// 	}
// }
