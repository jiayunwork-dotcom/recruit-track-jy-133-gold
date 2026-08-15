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

func GetCandidatePipeline(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	positionID := c.Query("positionId")
	status := c.Query("status")

	if models.IsManager(user.Role) && user.Department != "" {
		var position models.Position
		if err := config.DB.Where("id = ? AND deleted_at IS NULL", positionID).First(&position).Error; err == nil {
			if position.Department != user.Department {
				c.JSON(http.StatusForbidden, gin.H{"error": "无权查看其他部门的流水线"})
				return
			}
		}
	}

	var cpList []models.CandidatePosition
	query := config.DB.Where("position_id = ?", positionID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&cpList).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	type PipelineItem struct {
		models.CandidatePosition
		CandidateName  string `json:"candidateName"`
		CandidateEmail string `json:"candidateEmail"`
		PositionName   string `json:"positionName"`
	}

	var results []PipelineItem
	for _, cp := range cpList {
		var candidate models.Candidate
		config.DB.Where("id = ?", cp.CandidateID).First(&candidate)

		var position models.Position
		config.DB.Where("id = ?", cp.PositionID).First(&position)

		results = append(results, PipelineItem{
			CandidatePosition: cp,
			CandidateName:     candidate.Name,
			CandidateEmail:    candidate.Email,
			PositionName:      position.Name,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

func AdvanceStage(c *gin.Context) {
	id := c.Param("id")
	var cp models.CandidatePosition

	if err := config.DB.Where("id = ?", id).First(&cp).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "流水线记录不存在"})
		return
	}

	if cp.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前状态不允许流转"})
		return
	}

	var req struct {
		Action string `json:"action" binding:"required"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var position models.Position
	config.DB.Where("id = ?", cp.PositionID).First(&position)

	stages := position.PipelineStages
	currentIdx := -1
	for i, s := range stages {
		if s.Name == cp.CurrentStage {
			currentIdx = i
			break
		}
	}

	action, err := ParseAdvanceAction(req.Action)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效操作"})
		return
	}
	switch action {
	case "advance":
		if currentIdx < len(stages)-1 {
			history := models.StageHistory{
				CandidatePositionID: cp.ID,
				FromStage:           cp.CurrentStage,
				ToStage:             stages[currentIdx+1].Name,
				Action:              "advance",
			}
			config.DB.Create(&history)
			cp.CurrentStage = stages[currentIdx+1].Name
			cp.Status = "active"
		} else {
			history := models.StageHistory{
				CandidatePositionID: cp.ID,
				FromStage:           cp.CurrentStage,
				ToStage:             "completed",
				Action:              "advance",
			}
			config.DB.Create(&history)
			cp.Status = "completed"
		}
	case "reject":
		history := models.StageHistory{
			CandidatePositionID: cp.ID,
			FromStage:           cp.CurrentStage,
			ToStage:             "rejected",
			Action:              "reject",
			Reason:              req.Reason,
		}
		config.DB.Create(&history)
		cp.Status = "rejected"
		cp.RejectReason = req.Reason
	case "fallback":
		if currentIdx > 0 {
			history := models.StageHistory{
				CandidatePositionID: cp.ID,
				FromStage:           cp.CurrentStage,
				ToStage:             stages[currentIdx-1].Name,
				Action:              "fallback",
			}
			config.DB.Create(&history)
			cp.CurrentStage = stages[currentIdx-1].Name
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "已在第一阶段，无法回退"})
			return
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效操作"})
		return
	}

	config.DB.Save(&cp)
	c.JSON(http.StatusOK, gin.H{"data": cp})
}

func GetPipelineBoard(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	positionID := c.Param("positionId")
	var position models.Position

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", positionID).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	if models.IsManager(user.Role) && user.Department != "" && position.Department != user.Department {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权查看其他部门的流水线"})
		return
	}

	var cpList []models.CandidatePosition
	config.DB.Where("position_id = ?", positionID).Find(&cpList)

	type BoardCandidate struct {
		ID             uuid.UUID `json:"id"`
		CandidateID    uuid.UUID `json:"candidateId"`
		CandidateName  string    `json:"candidateName"`
		CandidateEmail string    `json:"candidateEmail"`
		CurrentCompany string    `json:"currentCompany"`
		ExpectedSalary int       `json:"expectedSalary"`
		Source         string    `json:"source"`
		Status         string    `json:"status"`
	}

	type BoardColumn struct {
		StageName  string           `json:"stageName"`
		Candidates []BoardCandidate `json:"candidates"`
	}

	board := make(map[string][]BoardCandidate)
	for _, stage := range position.PipelineStages {
		board[stage.Name] = []BoardCandidate{}
	}

	for _, cp := range cpList {
		var candidate models.Candidate
		config.DB.Where("id = ?", cp.CandidateID).First(&candidate)

		expectedSalary := candidate.ExpectedSalary
		if models.IsInterviewer(user.Role) {
			expectedSalary = 0
		}

		bc := BoardCandidate{
			ID:             cp.ID,
			CandidateID:    cp.CandidateID,
			CandidateName:  candidate.Name,
			CandidateEmail: candidate.Email,
			CurrentCompany: candidate.CurrentCompany,
			ExpectedSalary: expectedSalary,
			Source:         candidate.Source,
			Status:         cp.Status,
		}

		stageName := cp.CurrentStage
		if cp.Status == "rejected" {
			stageName = "rejected"
		}
		board[stageName] = append(board[stageName], bc)
	}

	var columns []BoardColumn
	for _, stage := range position.PipelineStages {
		columns = append(columns, BoardColumn{
			StageName:  stage.Name,
			Candidates: board[stage.Name],
		})
	}

	if candidates, ok := board["rejected"]; ok && len(candidates) > 0 {
		columns = append(columns, BoardColumn{
			StageName:  "rejected",
			Candidates: candidates,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": columns})
}

func init() {
	_ = time.Now
	_ = uuid.Nil
}
