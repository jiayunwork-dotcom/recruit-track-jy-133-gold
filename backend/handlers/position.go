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

type CreatePositionRequest struct {
	Name           string                `json:"name" binding:"required"`
	Department     string                `json:"department" binding:"required"`
	Location       string                `json:"location"`
	SalaryMin      int                   `json:"salaryMin"`
	SalaryMax      int                   `json:"salaryMax"`
	Description    string                `json:"description"`
	Headcount      int                   `json:"headcount"`
	Urgency        string                `json:"urgency"`
	PipelineStages models.PipelineStages `json:"pipelineStages"`
}

type UpdatePositionRequest struct {
	Name           *string               `json:"name"`
	Department     *string               `json:"department"`
	Location       *string               `json:"location"`
	SalaryMin      *int                  `json:"salaryMin"`
	SalaryMax      *int                  `json:"salaryMax"`
	Description    *string               `json:"description"`
	Headcount      *int                  `json:"headcount"`
	Urgency        *string               `json:"urgency"`
	PipelineStages models.PipelineStages `json:"pipelineStages"`
}

func GetPositions(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	var positions []models.Position
	query := config.DB.Where("deleted_at IS NULL")

	if models.IsManager(user.Role) && user.Department != "" {
		query = query.Where("department = ?", user.Department)
	} else if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if department := c.Query("department"); department != "" {
		if models.IsHR(user.Role) {
			query = query.Where("department = ?", department)
		}
	}

	if keyword := c.Query("keyword"); keyword != "" {
		query = query.Where("name ILIKE ?", "%"+keyword+"%")
	}

	if err := query.Order("created_at DESC").Find(&positions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if models.IsInterviewer(user.Role) {
		for i := range positions {
			positions[i].SalaryMin = 0
			positions[i].SalaryMax = 0
		}
	}

	c.JSON(http.StatusOK, gin.H{"data": positions})
}

func GetPosition(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	id := c.Param("id")
	var position models.Position

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	if models.IsManager(user.Role) && user.Department != "" && position.Department != user.Department {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权查看其他部门的职位"})
		return
	}

	if models.IsInterviewer(user.Role) {
		position.SalaryMin = 0
		position.SalaryMax = 0
	}

	c.JSON(http.StatusOK, gin.H{"data": position})
}

func CreatePosition(c *gin.Context) {
	var req CreatePositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if req.Headcount <= 0 {
		req.Headcount = 1
	}
	if req.Urgency == "" {
		req.Urgency = "normal"
	}
	if len(req.PipelineStages) == 0 {
		req.PipelineStages = models.PipelineStages{
			{Name: "简历筛选", Order: 0, Required: true},
			{Name: "电话面", Order: 1, Required: false},
			{Name: "技术面", Order: 2, Required: true},
			{Name: "HR面", Order: 3, Required: true},
			{Name: "Offer审批", Order: 4, Required: true},
			{Name: "入职", Order: 5, Required: true},
		}
	}

	position := models.Position{
		Name:           req.Name,
		Department:     req.Department,
		Location:       req.Location,
		SalaryMin:      req.SalaryMin,
		SalaryMax:      req.SalaryMax,
		Description:    req.Description,
		Headcount:      req.Headcount,
		Urgency:        req.Urgency,
		Status:         "draft",
		PipelineStages: req.PipelineStages,
	}

	if err := config.DB.Create(&position).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": position})
}

func UpdatePosition(c *gin.Context) {
	user := middleware.GetCurrentUser(c)
	id := c.Param("id")
	var position models.Position

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	if models.IsManager(user.Role) && user.Department != "" && position.Department != user.Department {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权修改其他部门的职位"})
		return
	}

	if position.Status == "closed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "已关闭的职位不能编辑"})
		return
	}

	var req UpdatePositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Department != nil {
		updates["department"] = *req.Department
	}
	if req.Location != nil {
		updates["location"] = *req.Location
	}
	if req.SalaryMin != nil {
		updates["salary_min"] = *req.SalaryMin
	}
	if req.SalaryMax != nil {
		updates["salary_max"] = *req.SalaryMax
	}
	if req.Headcount != nil {
		updates["headcount"] = *req.Headcount
	}
	if req.Urgency != nil {
		updates["urgency"] = *req.Urgency
	}
	if req.PipelineStages != nil {
		updates["pipeline_stages"] = req.PipelineStages
	}

	if req.Description != nil {
		newDesc := *req.Description
		updates["description"] = newDesc
		
		if position.Status == "recruiting" && newDesc != position.Description {
			changeLog := models.PositionChangeLog{
				PositionID: position.ID,
				Field:      "description",
				OldValue:   position.Description,
				NewValue:   newDesc,
				ChangedBy:  "hr",
			}
			_ = config.DB.Create(&changeLog)
		}
	}

	if len(updates) > 0 {
		if err := config.DB.Model(&position).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败: " + err.Error()})
			return
		}
	}

	config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&position)
	c.JSON(http.StatusOK, gin.H{"data": position})
}

func UpdatePositionStatus(c *gin.Context) {
	id := c.Param("id")
	var position models.Position

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	validTransitions := map[string][]string{
		"draft":     {"recruiting"},
		"recruiting": {"paused", "closed"},
		"paused":    {"recruiting", "closed"},
	}

	allowed, ok := validTransitions[position.Status]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前状态不允许变更"})
		return
	}

	valid := false
	for _, s := range allowed {
		if s == req.Status {
			valid = true
			break
		}
	}
	if !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不允许从 " + position.Status + " 变更为 " + req.Status})
		return
	}

	config.DB.Model(&position).Update("status", req.Status)
	c.JSON(http.StatusOK, gin.H{"data": position})
}

func CopyPosition(c *gin.Context) {
	id := c.Param("id")
	var position models.Position

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	newPosition := models.Position{
		Name:           position.Name + " (副本)",
		Department:     position.Department,
		Location:       position.Location,
		SalaryMin:      position.SalaryMin,
		SalaryMax:      position.SalaryMax,
		Description:    position.Description,
		Headcount:      position.Headcount,
		Urgency:        position.Urgency,
		Status:         "draft",
		PipelineStages: position.PipelineStages,
	}

	if err := config.DB.Create(&newPosition).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "复制失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": newPosition})
}

func DeletePosition(c *gin.Context) {
	id := c.Param("id")
	var position models.Position

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	config.DB.Delete(&position)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func GetPositionChangeLogs(c *gin.Context) {
	id := c.Param("id")
	var logs []models.PositionChangeLog

	if err := config.DB.Where("position_id = ?", id).Order("created_at DESC").Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": logs})
}

func GetPipelineStages(c *gin.Context) {
	id := c.Param("id")
	var position models.Position

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": position.PipelineStages})
}

func UpdatePipelineStages(c *gin.Context) {
	id := c.Param("id")
	var position models.Position

	if err := config.DB.Where("id = ? AND deleted_at IS NULL", id).First(&position).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "职位不存在"})
		return
	}

	if position.Status != "draft" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只有草稿状态的职位才能修改流水线阶段"})
		return
	}

	var stages models.PipelineStages
	if err := c.ShouldBindJSON(&stages); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	config.DB.Model(&position).Update("pipeline_stages", stages)
	config.DB.Where("id = ?", id).First(&position)

	c.JSON(http.StatusOK, gin.H{"data": position.PipelineStages})
}

func init() {
	_ = time.Now
	_ = uuid.Nil
}
