package handlers

import (
	"net/http"
	"time"

	"recruit-track/config"
	"recruit-track/middleware"
	"recruit-track/models"

	"github.com/gin-gonic/gin"
)

func GetDashboardStats(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	var positionCount int64
	var candidateCount int64
	var interviewCount int64
	var offerCount int64

	positionQuery := config.DB.Model(&models.Position{}).Where("deleted_at IS NULL")
	if models.IsManager(user.Role) && user.Department != "" {
		positionQuery = positionQuery.Where("department = ?", user.Department)
	}
	positionQuery.Count(&positionCount)

	if models.IsManager(user.Role) && user.Department != "" {
		var positions []models.Position
		config.DB.Where("department = ? AND deleted_at IS NULL", user.Department).Find(&positions)
		var positionIDs []string
		for _, p := range positions {
			positionIDs = append(positionIDs, p.ID.String())
		}
		if len(positionIDs) > 0 {
			var cpList []models.CandidatePosition
			config.DB.Where("position_id IN ?", positionIDs).Find(&cpList)
			var candidateIDs []string
			for _, cp := range cpList {
				candidateIDs = append(candidateIDs, cp.CandidateID.String())
			}
			if len(candidateIDs) > 0 {
				config.DB.Model(&models.Candidate{}).Where("id IN ? AND deleted_at IS NULL", candidateIDs).Count(&candidateCount)
			}
			var cpIDs []string
			for _, cp := range cpList {
				cpIDs = append(cpIDs, cp.ID.String())
			}
			if len(cpIDs) > 0 {
				config.DB.Model(&models.Interview{}).Where("candidate_position_id IN ? AND status = 'scheduled'", cpIDs).Count(&interviewCount)
				config.DB.Model(&models.Offer{}).Where("candidate_position_id IN ? AND status = 'pending'", cpIDs).Count(&offerCount)
			}
		}
	} else {
		config.DB.Model(&models.Candidate{}).Where("deleted_at IS NULL").Count(&candidateCount)
		config.DB.Model(&models.Interview{}).Where("status = 'scheduled'").Count(&interviewCount)
		config.DB.Model(&models.Offer{}).Where("status = 'pending'").Count(&offerCount)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"positionCount":  positionCount,
			"candidateCount": candidateCount,
			"interviewCount": interviewCount,
			"offerCount":     offerCount,
		},
	})
}

func GetRecruitmentFunnel(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	positionID := c.Query("positionId")
	if positionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少职位ID"})
		return
	}

	var position models.Position
	if err := config.DB.Where("id = ? AND deleted_at IS NULL", positionID).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	if models.IsManager(user.Role) && user.Department != "" && position.Department != user.Department {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权查看其他部门的统计数据"})
		return
	}

	var cpList []models.CandidatePosition
	config.DB.Where("position_id = ?", positionID).Find(&cpList)

	type FunnelStage struct {
		StageName string `json:"stageName"`
		Count     int    `json:"count"`
	}

	var funnel []FunnelStage
	for _, stage := range position.PipelineStages {
		count := 0
		for _, cp := range cpList {
			if CountAtFunnelStage(cp.CurrentStage, cp.Status, stage.Name) {
				count++
			}
		}
		funnel = append(funnel, FunnelStage{
			StageName: stage.Name,
			Count:     count,
		})
	}

	rejectedCount := 0
	for _, cp := range cpList {
		if cp.Status == "rejected" {
			rejectedCount++
		}
	}
	funnel = append(funnel, FunnelStage{
		StageName: "rejected",
		Count:     rejectedCount,
	})

	c.JSON(http.StatusOK, gin.H{"data": funnel})
}

func GetAverageCycleTime(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	department := c.Query("department")

	if models.IsManager(user.Role) && user.Department != "" {
		department = user.Department
	}

	var cpList []models.CandidatePosition
	query := config.DB.Where("status IN ?", []string{"completed", "rejected"})
	if department != "" {
		var positions []models.Position
		config.DB.Where("department = ? AND deleted_at IS NULL", department).Find(&positions)
		var positionIDs []string
		for _, p := range positions {
			positionIDs = append(positionIDs, p.ID.String())
		}
		query = query.Where("position_id IN ?", positionIDs)
	}

	query.Find(&cpList)

	type CycleStat struct {
		Department string  `json:"department"`
		AvgDays    float64 `json:"avgDays"`
		Count      int     `json:"count"`
	}

	deptMap := make(map[string][]float64)
	for _, cp := range cpList {
		var position models.Position
		config.DB.Where("id = ?", cp.PositionID).First(&position)

		days := cp.UpdatedAt.Sub(cp.CreatedAt).Hours() / 24
		deptMap[position.Department] = append(deptMap[position.Department], days)
	}

	var stats []CycleStat
	for dept, days := range deptMap {
		stats = append(stats, CycleStat{
			Department: dept,
			AvgDays:    AverageCycleDays(days),
			Count:      len(days),
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": stats})
}

func GetSourceEffectiveness(c *gin.Context) {
	var candidates []models.Candidate
	config.DB.Where("deleted_at IS NULL").Find(&candidates)

	type SourceStat struct {
		Source       string `json:"source"`
		TotalCount   int    `json:"totalCount"`
		HiredCount   int    `json:"hiredCount"`
		HiredRate    float64 `json:"hiredRate"`
	}

	sourceMap := make(map[string]*SourceStat)

	for _, candidate := range candidates {
		src := candidate.Source
		if src == "" {
			src = "unknown"
		}
		if _, ok := sourceMap[src]; !ok {
			sourceMap[src] = &SourceStat{Source: src}
		}
		sourceMap[src].TotalCount++

		var cpList []models.CandidatePosition
		config.DB.Where("candidate_id = ? AND status = 'completed'", candidate.ID).Find(&cpList)
		if len(cpList) > 0 {
			sourceMap[src].HiredCount++
		}
	}

	var stats []SourceStat
	for _, stat := range sourceMap {
		if stat.TotalCount > 0 {
			stat.HiredRate = SourceHiredRate(stat.HiredCount, stat.TotalCount)
		}
		stats = append(stats, *stat)
	}

	c.JSON(http.StatusOK, gin.H{"data": stats})
}

func GetInterviewerWorkload(c *gin.Context) {
	var interviews []models.Interview
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	config.DB.Where("scheduled_at >= ?", monthStart).Find(&interviews)

	type InterviewerStat struct {
		InterviewerID string  `json:"interviewerId"`
		InterviewCount int    `json:"interviewCount"`
		AvgScore      float64 `json:"avgScore"`
	}

	interviewerMap := make(map[string]*InterviewerStat)

	for _, interview := range interviews {
		for _, interviewerID := range interview.InterviewerIDs {
			if _, ok := interviewerMap[interviewerID]; !ok {
				interviewerMap[interviewerID] = &InterviewerStat{InterviewerID: interviewerID}
			}
			interviewerMap[interviewerID].InterviewCount++
		}
	}

	for id, stat := range interviewerMap {
		var evals []models.Evaluation
		config.DB.Joins("JOIN interviews ON interviews.id = evaluations.interview_id").
			Where("interviews.interviewer_ids::jsonb @> ?::jsonb AND evaluations.submitted_at >= ?", `["`+id+`"]`, monthStart).
			Find(&evals)

		if len(evals) > 0 {
			totalScore := 0
			totalDims := 0
			for _, eval := range evals {
				for _, dim := range eval.Dimensions {
					totalScore += dim.Score
					totalDims++
				}
			}
			if totalDims > 0 {
				stat.AvgScore = float64(totalScore) / float64(totalDims)
			}
		}
	}

	var stats []InterviewerStat
	for _, stat := range interviewerMap {
		stats = append(stats, *stat)
	}

	c.JSON(http.StatusOK, gin.H{"data": stats})
}

func GetUrgentPositionWarnings(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	fourteenDaysAgo := time.Now().AddDate(0, 0, -14)

	var positions []models.Position
	query := config.DB.Where("urgency IN ? AND status = ? AND created_at < ? AND deleted_at IS NULL",
		[]string{"urgent", "critical"}, "recruiting", fourteenDaysAgo)

	if models.IsManager(user.Role) && user.Department != "" {
		query = query.Where("department = ?", user.Department)
	}

	query.Find(&positions)

	type Warning struct {
		PositionID   string `json:"positionId"`
		PositionName string `json:"positionName"`
		Department   string `json:"department"`
		Urgency      string `json:"urgency"`
		DaysOpen     int    `json:"daysOpen"`
	}

	var warnings []Warning
	for _, p := range positions {
		days := int(time.Since(p.CreatedAt).Hours() / 24)
		warnings = append(warnings, Warning{
			PositionID:   p.ID.String(),
			PositionName: p.Name,
			Department:   p.Department,
			Urgency:      p.Urgency,
			DaysOpen:     days,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": warnings})
}

func init() {
	_ = time.Now
}
