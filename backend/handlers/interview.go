package handlers

import (
	"net/http"
	"time"

	"recruit-track/config"
	"recruit-track/middleware"
	"recruit-track/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetInterviews(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	var interviews []models.Interview
	query := config.DB

	if models.IsInterviewer(user.Role) {
		query = query.Where("interviewer_ids::jsonb @> ?::jsonb", `["`+user.UserID+`"]`)
	} else if models.IsManager(user.Role) && user.Department != "" {
		var positions []models.Position
		config.DB.Where("department = ? AND deleted_at IS NULL", user.Department).Find(&positions)
		var positionIDs []string
		for _, p := range positions {
			positionIDs = append(positionIDs, p.ID.String())
		}
		if len(positionIDs) > 0 {
			var cpList []models.CandidatePosition
			config.DB.Where("position_id IN ?", positionIDs).Find(&cpList)
			var cpIDs []string
			for _, cp := range cpList {
				cpIDs = append(cpIDs, cp.ID.String())
			}
			if len(cpIDs) > 0 {
				query = query.Where("candidate_position_id IN ?", cpIDs)
			} else {
				query = query.Where("1 = 0")
			}
		} else {
			query = query.Where("1 = 0")
		}
	} else if interviewerID := c.Query("interviewerId"); interviewerID != "" {
		query = query.Where("interviewer_ids::jsonb @> ?::jsonb", `["`+interviewerID+`"]`)
	}

	if date := c.Query("date"); date != "" {
		start, _ := time.Parse("2006-01-02", date)
		end := start.Add(24 * time.Hour)
		query = query.Where("scheduled_at >= ? AND scheduled_at < ?", start, end)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Order("scheduled_at ASC").Find(&interviews).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": interviews})
}

func CreateInterview(c *gin.Context) {
	var req struct {
		CandidatePositionID string         `json:"candidatePositionId" binding:"required"`
		Stage               string         `json:"stage" binding:"required"`
		InterviewerIDs      models.StringArray `json:"interviewerIds" binding:"required"`
		ScheduledAt         time.Time      `json:"scheduledAt" binding:"required"`
		Duration            int            `json:"duration"`
		Format              string         `json:"format"`
		Location            string         `json:"location"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	duration := req.Duration
	if duration <= 0 {
		duration = 60
	}

	for _, interviewerID := range req.InterviewerIDs {
		var conflicts []models.Interview
		startTime := req.ScheduledAt
		endTime := startTime.Add(time.Duration(duration) * time.Minute)

		config.DB.Where(
			"interviewer_ids::jsonb @> ?::jsonb AND scheduled_at < ? AND (scheduled_at + (duration || ' minutes')::interval) > ? AND status != 'cancelled'",
			`["`+interviewerID+`"]`, endTime, startTime,
		).Find(&conflicts)

		if len(conflicts) > 0 {
			c.JSON(http.StatusConflict, gin.H{
				"error":       "面试官 " + interviewerID + " 时间冲突",
				"conflicts":   conflicts,
			})
			return
		}
	}

	interview := models.Interview{
		CandidatePositionID: uuid.MustParse(req.CandidatePositionID),
		Stage:               req.Stage,
		InterviewerIDs:      req.InterviewerIDs,
		ScheduledAt:         req.ScheduledAt,
		Duration:            duration,
		Format:              req.Format,
		Location:            req.Location,
		Status:              "scheduled",
	}

	if err := config.DB.Create(&interview).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	for _, interviewerID := range req.InterviewerIDs {
		notification := models.Notification{
			UserID:  interviewerID,
			Type:    "interview_scheduled",
			Title:   "新面试安排",
			Content: "您有一个新的面试安排，请查看详情",
		}
		config.DB.Create(&notification)
	}

	c.JSON(http.StatusCreated, gin.H{"data": interview})
}

func GetInterview(c *gin.Context) {
	id := c.Param("id")
	var interview models.Interview

	if err := config.DB.Where("id = ?", id).First(&interview).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "面试不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": interview})
}

func CancelInterview(c *gin.Context) {
	id := c.Param("id")
	var interview models.Interview

	if err := config.DB.Where("id = ?", id).First(&interview).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "面试不存在"})
		return
	}

	config.DB.Model(&interview).Update("status", "cancelled")
	c.JSON(http.StatusOK, gin.H{"message": "取消成功"})
}

func SubmitEvaluation(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	interviewID := c.Param("id")
	var interview models.Interview

	if err := config.DB.Where("id = ?", interviewID).First(&interview).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "面试不存在"})
		return
	}

	var req struct {
		InterviewerID  string                `json:"interviewerId"`
		Dimensions     models.EvalDimensions `json:"dimensions" binding:"required"`
		Comment        string                `json:"comment"`
		Recommendation string                `json:"recommendation" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	interviewerID := req.InterviewerID
	if models.IsInterviewer(user.Role) {
		interviewerID = user.UserID
		isAssigned := false
		for _, id := range interview.InterviewerIDs {
			if id == user.UserID {
				isAssigned = true
				break
			}
		}
		if !isAssigned {
			c.JSON(http.StatusForbidden, gin.H{"error": "您不是该面试的面试官"})
			return
		}
	}

	if interviewerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少面试官ID"})
		return
	}

	var existing models.Evaluation
	if err := config.DB.Where("interview_id = ? AND interviewer_id = ?", interviewID, interviewerID).First(&existing).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "已提交过评价，不可修改"})
		return
	}

	evaluation := models.Evaluation{
		InterviewID:    interview.ID,
		InterviewerID:  interviewerID,
		Dimensions:     req.Dimensions,
		Comment:        req.Comment,
		Recommendation: req.Recommendation,
		SubmittedAt:    time.Now(),
	}

	if err := config.DB.Create(&evaluation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交失败"})
		return
	}

	config.DB.Model(&interview).Update("status", "completed")

	c.JSON(http.StatusCreated, gin.H{"data": evaluation})
}

func GetEvaluations(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	interviewID := c.Param("id")
	var interview models.Interview

	if err := config.DB.Where("id = ?", interviewID).First(&interview).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "面试不存在"})
		return
	}

	if models.IsInterviewer(user.Role) {
		isAssigned := false
		for _, id := range interview.InterviewerIDs {
			if id == user.UserID {
				isAssigned = true
				break
			}
		}
		if !isAssigned {
			c.JSON(http.StatusForbidden, gin.H{"error": "无权查看该面试的评价"})
			return
		}
	}

	var evaluations []models.Evaluation
	query := config.DB.Where("interview_id = ?", interviewID)

	if models.IsInterviewer(user.Role) {
		query = query.Where("interviewer_id = ?", user.UserID)
	}

	if err := query.Find(&evaluations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": evaluations})
}

func init() {
	_ = time.Now
	_ = uuid.Nil
}
