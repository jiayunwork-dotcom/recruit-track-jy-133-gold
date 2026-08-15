package handlers

import (
	"net/http"
	"strings"
	"time"

	"recruit-track/config"
	"recruit-track/middleware"
	"recruit-track/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CreateCandidateRequest struct {
	Name           string `json:"name" binding:"required"`
	Phone          string `json:"phone"`
	Email          string `json:"email" binding:"required"`
	CurrentCompany string `json:"currentCompany"`
	ExpectedSalary int    `json:"expectedSalary"`
	Source         string `json:"source"`
	ResumeURL      string `json:"resumeUrl"`
	Tags           models.StringArray `json:"tags"`
}

type UpdateCandidateRequest struct {
	Name           *string `json:"name"`
	Phone          *string `json:"phone"`
	Email          *string `json:"email"`
	CurrentCompany *string `json:"currentCompany"`
	ExpectedSalary *int    `json:"expectedSalary"`
	Source         *string `json:"source"`
	ResumeURL      *string `json:"resumeUrl"`
	Tags           models.StringArray `json:"tags"`
}

func GetCandidates(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	var candidates []models.Candidate
	query := config.DB.Where("deleted_at IS NULL")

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
				query = query.Where("id IN ?", candidateIDs)
			} else {
				query = query.Where("1 = 0")
			}
		} else {
			query = query.Where("1 = 0")
		}
	} else if models.IsInterviewer(user.Role) {
		var interviews []models.Interview
		config.DB.Where("interviewer_ids::jsonb @> ?::jsonb", `["`+user.UserID+`"]`).Find(&interviews)
		var cpIDs []string
		for _, interview := range interviews {
			cpIDs = append(cpIDs, interview.CandidatePositionID.String())
		}
		if len(cpIDs) > 0 {
			var cpList []models.CandidatePosition
			config.DB.Where("id IN ?", cpIDs).Find(&cpList)
			var candidateIDs []string
			for _, cp := range cpList {
				candidateIDs = append(candidateIDs, cp.CandidateID.String())
			}
			if len(candidateIDs) > 0 {
				query = query.Where("id IN ?", candidateIDs)
			} else {
				query = query.Where("1 = 0")
			}
		} else {
			query = query.Where("1 = 0")
		}
	}

	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name ILIKE ? OR email ILIKE ? OR current_company ILIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if source := c.Query("source"); source != "" && models.IsHR(user.Role) {
		query = query.Where("source = ?", source)
	}
	if tag := c.Query("tag"); tag != "" && models.IsHR(user.Role) {
		query = query.Where("tags::jsonb @> ?::jsonb", `["`+tag+`"]`)
	}

	if err := query.Order("created_at DESC").Find(&candidates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if models.IsInterviewer(user.Role) {
		for i := range candidates {
			candidates[i].Phone = ""
			candidates[i].ExpectedSalary = 0
			candidates[i].ResumeURL = ""
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": candidates})
}

func GetCandidate(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	id := c.Param("id")
	var candidate models.Candidate

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&candidate).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "候选人不存在"})
		return
	}

	if models.IsInterviewer(user.Role) {
		var interviews []models.Interview
		config.DB.Where("interviewer_ids::jsonb @> ?::jsonb", `["`+user.UserID+`"]`).Find(&interviews)
		var cpIDs []string
		for _, interview := range interviews {
			cpIDs = append(cpIDs, interview.CandidatePositionID.String())
		}
		if len(cpIDs) > 0 {
			var cpList []models.CandidatePosition
			config.DB.Where("id IN ? AND candidate_id = ?", cpIDs, id).Find(&cpList)
			if len(cpList) == 0 {
				c.JSON(http.StatusForbidden, gin.H{"error": "无权查看该候选人信息"})
				return
			}
		} else {
			c.JSON(http.StatusForbidden, gin.H{"error": "无权查看该候选人信息"})
			return
		}
		candidate.Phone = ""
		candidate.ExpectedSalary = 0
		candidate.ResumeURL = ""
	} else if models.IsManager(user.Role) && user.Department != "" {
		var positions []models.Position
		config.DB.Where("department = ? AND deleted_at IS NULL", user.Department).Find(&positions)
		var positionIDs []string
		for _, p := range positions {
			positionIDs = append(positionIDs, p.ID.String())
		}
		if len(positionIDs) > 0 {
			var cpList []models.CandidatePosition
			config.DB.Where("position_id IN ? AND candidate_id = ?", positionIDs, id).Find(&cpList)
			if len(cpList) == 0 {
				c.JSON(http.StatusForbidden, gin.H{"error": "无权查看其他部门的候选人"})
				return
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": candidate})
}

func CreateCandidate(c *gin.Context) {
	var req CreateCandidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if req.Phone != "" {
		var existing models.Candidate
		if err := config.DB.Where("phone = ? AND deleted_at IS NULL", req.Phone).First(&existing).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{
				"error":       "该候选人已存在(手机号重复)",
				"duplicateId": existing.ID,
			})
			return
		}
	}

	var existing models.Candidate
	if err := config.DB.Where("email = ? AND deleted_at IS NULL", req.Email).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error":       "该候选人已存在(邮箱重复)",
			"duplicateId": existing.ID,
		})
		return
	}

	candidate := models.Candidate{
		Name:           req.Name,
		Phone:          req.Phone,
		Email:          req.Email,
		CurrentCompany: req.CurrentCompany,
		ExpectedSalary: req.ExpectedSalary,
		Source:         req.Source,
		ResumeURL:      req.ResumeURL,
		Tags:           req.Tags,
	}

	if err := config.DB.Create(&candidate).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": candidate})
}

func UpdateCandidate(c *gin.Context) {
	id := c.Param("id")
	var candidate models.Candidate

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&candidate).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "候选人不存在"})
		return
	}

	var req UpdateCandidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.Email != nil {
		updates["email"] = *req.Email
	}
	if req.CurrentCompany != nil {
		updates["current_company"] = *req.CurrentCompany
	}
	if req.ExpectedSalary != nil {
		updates["expected_salary"] = *req.ExpectedSalary
	}
	if req.Source != nil {
		updates["source"] = *req.Source
	}
	if req.ResumeURL != nil {
		updates["resume_url"] = *req.ResumeURL
	}
	if req.Tags != nil {
		updates["tags"] = req.Tags
	}

	if len(updates) > 0 {
		if err := config.DB.Model(&candidate).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败: " + err.Error()})
			return
		}
	}

	config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&candidate)
	c.JSON(http.StatusOK, gin.H{"data": candidate})
}

func DeleteCandidate(c *gin.Context) {
	id := c.Param("id")
	var candidate models.Candidate

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&candidate).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "候选人不存在"})
		return
	}

	config.DB.Delete(&candidate)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func AssociateCandidateToPosition(c *gin.Context) {
	id := c.Param("id")
	var candidate models.Candidate

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&candidate).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "候选人不存在"})
		return
	}

	var req struct {
		PositionID string `json:"positionId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var position models.Position
	if err := config.DB.Where("id = ? AND deleted_at IS NULL", req.PositionID).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	var existing models.CandidatePosition
	if err := config.DB.Where("candidate_id = ? AND position_id = ? AND status != 'rejected'", id, req.PositionID).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "该候选人已关联到此职位"})
		return
	}

	var rejectedRecord models.CandidatePosition
	sixMonthsAgo := time.Now().AddDate(0, -6, 0)
	if err := config.DB.Where("candidate_id = ? AND position_id = ? AND status = 'rejected' AND updated_at > ?", id, req.PositionID, sixMonthsAgo).First(&rejectedRecord).Error; err == nil {
		cp := models.CandidatePosition{
			CandidateID:      candidate.ID,
			PositionID:       position.ID,
			CurrentStage:     position.PipelineStages[0].Name,
			Status:           "active",
			IsDuplicate:      true,
			PrevRejectAt:     &rejectedRecord.UpdatedAt,
			PrevRejectReason: rejectedRecord.RejectReason,
		}
		config.DB.Create(&cp)
		c.JSON(http.StatusCreated, gin.H{
			"data":    cp,
			"warning": "重复投递: 该候选人6个月内曾应聘此职位被淘汰",
		})
		return
	}

	firstStage := ""
	if len(position.PipelineStages) > 0 {
		firstStage = position.PipelineStages[0].Name
	}

	cp := models.CandidatePosition{
		CandidateID:  candidate.ID,
		PositionID:   position.ID,
		CurrentStage: firstStage,
		Status:       "active",
	}

	if err := config.DB.Create(&cp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "关联失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": cp})
}

func GetCandidatePositions(c *gin.Context) {
	id := c.Param("id")
	var cpList []models.CandidatePosition

	if err := config.DB.Where("candidate_id = ?", id).Find(&cpList).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	type Result struct {
		models.CandidatePosition
		PositionName string `json:"positionName"`
		Department   string `json:"department"`
	}

	var results []Result
	for _, cp := range cpList {
		var position models.Position
		config.DB.Where("id = ?", cp.PositionID).First(&position)

		results = append(results, Result{
			CandidatePosition: cp,
			PositionName:      position.Name,
			Department:        position.Department,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

func GetCandidateTags(c *gin.Context) {
	var tags []models.CandidateTag
	if err := config.DB.Find(&tags).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tags})
}

func CreateCandidateTag(c *gin.Context) {
	var req struct {
		Name  string `json:"name" binding:"required"`
		Color string `json:"color"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var existing models.CandidateTag
	if err := config.DB.Where("name = ?", req.Name).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "标签名称已存在"})
		return
	}

	tag := models.CandidateTag{
		Name:  req.Name,
		Color: req.Color,
	}

	if err := config.DB.Create(&tag).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
			c.JSON(http.StatusConflict, gin.H{"error": "标签名称已存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": tag})
}

func GetCandidateDetail(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	id := c.Param("id")
	var candidate models.Candidate

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&candidate).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "候选人不存在"})
		return
	}

	if models.IsInterviewer(user.Role) {
		var interviews []models.Interview
		config.DB.Where("interviewer_ids::jsonb @> ?::jsonb", `["`+user.UserID+`"]`).Find(&interviews)
		var cpIDs []string
		for _, interview := range interviews {
			cpIDs = append(cpIDs, interview.CandidatePositionID.String())
		}
		if len(cpIDs) > 0 {
			var cpList []models.CandidatePosition
			config.DB.Where("id IN ? AND candidate_id = ?", cpIDs, id).Find(&cpList)
			if len(cpList) == 0 {
				c.JSON(http.StatusForbidden, gin.H{"error": "无权查看该候选人信息"})
				return
			}
		} else {
			c.JSON(http.StatusForbidden, gin.H{"error": "无权查看该候选人信息"})
			return
		}
		candidate.Phone = ""
		candidate.ExpectedSalary = 0
		candidate.ResumeURL = ""
	} else if models.IsManager(user.Role) && user.Department != "" {
		var positions []models.Position
		config.DB.Where("department = ? AND deleted_at IS NULL", user.Department).Find(&positions)
		var positionIDs []string
		for _, p := range positions {
			positionIDs = append(positionIDs, p.ID.String())
		}
		if len(positionIDs) > 0 {
			var cpList []models.CandidatePosition
			config.DB.Where("position_id IN ? AND candidate_id = ?", positionIDs, id).Find(&cpList)
			if len(cpList) == 0 {
				c.JSON(http.StatusForbidden, gin.H{"error": "无权查看其他部门的候选人"})
				return
			}
		}
	}

	var cpList []models.CandidatePosition
	if models.IsInterviewer(user.Role) {
		var interviews []models.Interview
		config.DB.Where("interviewer_ids::jsonb @> ?::jsonb", `["`+user.UserID+`"]`).Find(&interviews)
		var cpIDs []string
		for _, interview := range interviews {
			cpIDs = append(cpIDs, interview.CandidatePositionID.String())
		}
		config.DB.Where("candidate_id = ? AND id IN ?", id, cpIDs).Find(&cpList)
	} else if models.IsManager(user.Role) && user.Department != "" {
		var positions []models.Position
		config.DB.Where("department = ? AND deleted_at IS NULL", user.Department).Find(&positions)
		var positionIDs []string
		for _, p := range positions {
			positionIDs = append(positionIDs, p.ID.String())
		}
		config.DB.Where("candidate_id = ? AND position_id IN ?", id, positionIDs).Find(&cpList)
	} else {
		config.DB.Where("candidate_id = ?", id).Find(&cpList)
	}

	type PositionDetail struct {
		models.CandidatePosition
		PositionName  string                `json:"positionName"`
		Department    string                `json:"department"`
		StageHistory  []models.StageHistory `json:"stageHistory"`
	}

	var positions []PositionDetail
	for _, cp := range cpList {
		var position models.Position
		config.DB.Where("id = ?", cp.PositionID).First(&position)

		var history []models.StageHistory
		config.DB.Where("candidate_position_id = ?", cp.ID).Order("created_at ASC").Find(&history)

		positions = append(positions, PositionDetail{
			CandidatePosition: cp,
			PositionName:      position.Name,
			Department:        position.Department,
			StageHistory:      history,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"candidate": candidate,
			"positions": positions,
		},
	})
}

func DeleteCandidateTag(c *gin.Context) {
	id := c.Param("id")
	var tag models.CandidateTag

	if err := config.DB.Where("id = ?", id).First(&tag).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "标签不存在"})
		return
	}

	if err := config.DB.Delete(&tag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func ImportCandidates(c *gin.Context) {
	var candidates []CreateCandidateRequest
	if err := c.ShouldBindJSON(&candidates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	var created []models.Candidate
	var errors []string

	for i, req := range candidates {
		var existing models.Candidate
		if req.Phone != "" {
			if err := config.DB.Where("phone = ? AND deleted_at IS NULL", req.Phone).First(&existing).Error; err == nil {
				errors = append(errors, "第"+string(rune('0'+i))+"行: 手机号重复")
				continue
			}
		}
		if err := config.DB.Where("email = ? AND deleted_at IS NULL", req.Email).First(&existing).Error; err == nil {
			errors = append(errors, "第"+string(rune('0'+i))+"行: 邮箱重复")
			continue
		}

		candidate := models.Candidate{
			Name:           req.Name,
			Phone:          req.Phone,
			Email:          req.Email,
			CurrentCompany: req.CurrentCompany,
			ExpectedSalary: req.ExpectedSalary,
			Source:         req.Source,
		}

		if err := config.DB.Create(&candidate).Error; err != nil {
			errors = append(errors, "第"+string(rune('0'+i))+"行: 创建失败")
			continue
		}
		created = append(created, candidate)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   created,
		"errors": errors,
		"total":  len(candidates),
		"success": len(created),
	})
}

func init() {
	_ = time.Now
	_ = uuid.Nil
}
