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

func GetOffers(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	var offers []models.Offer
	query := config.DB

	if models.IsInterviewer(user.Role) {
		c.JSON(http.StatusForbidden, gin.H{"error": "权限不足"})
		return
	}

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
	}

	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Order("created_at DESC").Find(&offers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	type OfferResult struct {
		models.Offer
		CandidateName string `json:"candidateName"`
		PositionName  string `json:"positionName"`
		Department    string `json:"department"`
	}

	var results []OfferResult
	for _, offer := range offers {
		var cp models.CandidatePosition
		if err := config.DB.Where("id = ?", offer.CandidatePositionID).First(&cp).Error; err != nil {
			continue
		}

		var candidate models.Candidate
		config.DB.Where("id = ?", cp.CandidateID).First(&candidate)

		var position models.Position
		config.DB.Where("id = ?", cp.PositionID).First(&position)

		results = append(results, OfferResult{
			Offer:         offer,
			CandidateName: candidate.Name,
			PositionName:  position.Name,
			Department:    position.Department,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

func CreateOffer(c *gin.Context) {
	var req struct {
		CandidatePositionID string `json:"candidatePositionId" binding:"required"`
		Level               string `json:"level" binding:"required"`
		Salary              int    `json:"salary" binding:"required"`
		StartDate           string `json:"startDate" binding:"required"`
		ProbationMonths     int    `json:"probationMonths"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	probationMonths := req.ProbationMonths
	if probationMonths <= 0 {
		probationMonths = 3
	}

	offer := models.Offer{
		CandidatePositionID: uuid.MustParse(req.CandidatePositionID),
		Level:               req.Level,
		Salary:              req.Salary,
		StartDate:           req.StartDate,
		ProbationMonths:     probationMonths,
		Status:              "pending",
		SubmitCount:         1,
	}

	if err := config.DB.Create(&offer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": offer})
}

func ApproveOffer(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	id := c.Param("id")
	var offer models.Offer

	if err := config.DB.Where("id = ?", id).First(&offer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Offer不存在"})
		return
	}

	if models.IsManager(user.Role) && user.Department != "" {
		var cp models.CandidatePosition
		if err := config.DB.Where("id = ?", offer.CandidatePositionID).First(&cp).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "关联数据不存在"})
			return
		}
		var position models.Position
		if err := config.DB.Where("id = ?", cp.PositionID).First(&position).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
			return
		}
		if position.Department != user.Department {
			c.JSON(http.StatusForbidden, gin.H{"error": "无权审批其他部门的Offer"})
			return
		}
	}

	var req struct {
		ApproverID     string `json:"approverId" binding:"required"`
		Action         string `json:"action" binding:"required"`
		Comment        string `json:"comment"`
		ModifiedSalary int    `json:"modifiedSalary"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if offer.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前状态不允许审批"})
		return
	}

	approval := models.OfferApproval{
		ApproverID:     req.ApproverID,
		Action:         req.Action,
		Comment:        req.Comment,
		ModifiedSalary: req.ModifiedSalary,
		ActedAt:        time.Now(),
	}

	approvals := offer.Approvals
	approvals = append(approvals, approval)

	switch req.Action {
	case "approve":
		offer.Status = "approved"
	case "reject":
		offer.Status = "rejected"
	case "modify_approve":
		if req.ModifiedSalary > 0 {
			offer.Salary = req.ModifiedSalary
		}
		offer.Status = "approved"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效操作"})
		return
	}

	offer.Approvals = approvals
	config.DB.Save(&offer)

	c.JSON(http.StatusOK, gin.H{"data": offer})
}

func ResubmitOffer(c *gin.Context) {
	id := c.Param("id")
	var offer models.Offer

	if err := config.DB.Where("id = ?", id).First(&offer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Offer不存在"})
		return
	}

	if offer.Status != "rejected" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只有被驳回的Offer才能重新提交"})
		return
	}

	if offer.SubmitCount >= 3 {
		offer.Status = "failed"
		config.DB.Save(&offer)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "重新提交次数已达上限(3次)，Offer已自动标记为失败",
			"data":  offer,
		})
		return
	}

	var req struct {
		Level       string `json:"level"`
		Salary      int    `json:"salary"`
		StartDate   string `json:"startDate"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if req.Level != "" {
		offer.Level = req.Level
	}
	if req.Salary > 0 {
		offer.Salary = req.Salary
	}
	if req.StartDate != "" {
		offer.StartDate = req.StartDate
	}

	offer.Status = "pending"
	offer.SubmitCount++
	config.DB.Save(&offer)

	c.JSON(http.StatusOK, gin.H{"data": offer})
}

func init() {
	_ = time.Now
	_ = uuid.Nil
}
