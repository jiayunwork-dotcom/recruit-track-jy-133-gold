package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Position struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name           string          `gorm:"not null" json:"name"`
	Department     string          `gorm:"not null" json:"department"`
	Location       string          `json:"location"`
	SalaryMin      int             `json:"salaryMin"`
	SalaryMax      int             `json:"salaryMax"`
	Description    string          `gorm:"type:text" json:"description"`
	Headcount      int             `gorm:"not null;default:1" json:"headcount"`
	Urgency        string          `gorm:"not null;default:'normal'" json:"urgency"`
	Status         string          `gorm:"not null;default:'draft'" json:"status"`
	PipelineStages PipelineStages  `gorm:"type:jsonb;serializer:json" json:"pipelineStages"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"deletedAt,omitempty"`
}

func (p *Position) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type PipelineStages []PipelineStage

func (p PipelineStages) Value() (driver.Value, error) {
	return json.Marshal(p)
}

func (p *PipelineStages) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal PipelineStages value")
	}
	return json.Unmarshal(bytes, p)
}

type PipelineStage struct {
	Name     string `json:"name"`
	Order    int    `json:"order"`
	Required bool   `json:"required"`
}

type PositionChangeLog struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PositionID  uuid.UUID      `gorm:"type:uuid;index" json:"positionId"`
	Field       string         `json:"field"`
	OldValue    string         `json:"oldValue"`
	NewValue    string         `json:"newValue"`
	ChangedBy   string         `json:"changedBy"`
	CreatedAt   time.Time      `json:"createdAt"`
}

func (c *PositionChangeLog) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type Candidate struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name           string          `gorm:"not null" json:"name"`
	Phone          string          `json:"phone"`
	Email          string          `gorm:"not null" json:"email"`
	CurrentCompany string          `json:"currentCompany"`
	ExpectedSalary int             `json:"expectedSalary"`
	Source         string          `json:"source"`
	ResumeURL      string          `json:"resumeUrl"`
	Tags           StringArray     `gorm:"type:jsonb;serializer:json" json:"tags"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"deletedAt,omitempty"`
}

func (c *Candidate) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

type StringArray []string

func (s StringArray) Value() (driver.Value, error) {
	return json.Marshal(s)
}

func (s *StringArray) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal StringArray value")
	}
	return json.Unmarshal(bytes, s)
}

type CandidateTag struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"uniqueIndex;not null" json:"name"`
	Color     string         `json:"color"`
	CreatedAt time.Time      `json:"createdAt"`
}

func (t *CandidateTag) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

type CandidatePosition struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CandidateID   uuid.UUID      `gorm:"type:uuid;index" json:"candidateId"`
	PositionID    uuid.UUID      `gorm:"type:uuid;index" json:"positionId"`
	CurrentStage  string         `json:"currentStage"`
	Status        string         `gorm:"default:'active'" json:"status"`
	RejectReason  string         `json:"rejectReason"`
	IsDuplicate   bool           `gorm:"default:false" json:"isDuplicate"`
	PrevRejectAt  *time.Time     `json:"prevRejectAt,omitempty"`
	PrevRejectReason string      `json:"prevRejectReason"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
}

func (cp *CandidatePosition) BeforeCreate(tx *gorm.DB) error {
	if cp.ID == uuid.Nil {
		cp.ID = uuid.New()
	}
	return nil
}

type Interview struct {
	ID                  uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CandidatePositionID uuid.UUID      `gorm:"type:uuid;index" json:"candidatePositionId"`
	Stage               string         `json:"stage"`
	InterviewerIDs      StringArray    `gorm:"type:jsonb" json:"interviewerIds"`
	ScheduledAt         time.Time      `json:"scheduledAt"`
	Duration            int            `gorm:"default:60" json:"duration"`
	Format              string         `json:"format"`
	Location            string         `json:"location"`
	Status              string         `gorm:"default:'scheduled'" json:"status"`
	CreatedAt           time.Time      `json:"createdAt"`
	UpdatedAt           time.Time      `json:"updatedAt"`
}

func (i *Interview) BeforeCreate(tx *gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}

type Evaluation struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	InterviewID   uuid.UUID      `gorm:"type:uuid;index" json:"interviewId"`
	InterviewerID string         `json:"interviewerId"`
	Dimensions    EvalDimensions `gorm:"type:jsonb;serializer:json" json:"dimensions"`
	Comment       string         `json:"comment"`
	Recommendation string        `json:"recommendation"`
	SubmittedAt   time.Time      `json:"submittedAt"`
	CreatedAt     time.Time      `json:"createdAt"`
}

func (e *Evaluation) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}

type EvalDimensions []EvalDimension

func (e EvalDimensions) Value() (driver.Value, error) {
	return json.Marshal(e)
}

func (e *EvalDimensions) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal EvalDimensions value")
	}
	return json.Unmarshal(bytes, e)
}

type EvalDimension struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

type Offer struct {
	ID                    uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CandidatePositionID   uuid.UUID      `gorm:"type:uuid;index" json:"candidatePositionId"`
	Level                 string         `json:"level"`
	Salary                int            `json:"salary"`
	StartDate             string         `json:"startDate"`
	ProbationMonths       int            `gorm:"default:3" json:"probationMonths"`
	Status                string         `gorm:"default:'pending'" json:"status"`
	SubmitCount           int            `gorm:"default:0" json:"submitCount"`
	Approvals             OfferApprovals `gorm:"type:jsonb;serializer:json" json:"approvals"`
	CreatedAt             time.Time      `json:"createdAt"`
	UpdatedAt             time.Time      `json:"updatedAt"`
}

func (o *Offer) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}

type OfferApprovals []OfferApproval

func (o OfferApprovals) Value() (driver.Value, error) {
	return json.Marshal(o)
}

func (o *OfferApprovals) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal OfferApprovals value")
	}
	return json.Unmarshal(bytes, o)
}

type OfferApproval struct {
	ApproverID string     `json:"approverId"`
	Action     string     `json:"action"`
	Comment    string     `json:"comment"`
	ModifiedSalary int    `json:"modifiedSalary"`
	ActedAt    time.Time  `json:"actedAt"`
}

type StageHistory struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CandidatePositionID uuid.UUID    `gorm:"type:uuid;index" json:"candidatePositionId"`
	FromStage          string         `json:"fromStage"`
	ToStage            string         `json:"toStage"`
	Action             string         `json:"action"`
	Reason             string         `json:"reason"`
	CreatedAt          time.Time      `json:"createdAt"`
}

func (h *StageHistory) BeforeCreate(tx *gorm.DB) error {
	if h.ID == uuid.Nil {
		h.ID = uuid.New()
	}
	return nil
}

func (StageHistory) TableName() string {
	return "stage_histories"
}

type Notification struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    string         `gorm:"index" json:"userId"`
	Type      string         `json:"type"`
	Title     string         `json:"title"`
	Content   string         `json:"content"`
	IsRead    bool           `gorm:"default:false" json:"isRead"`
	CreatedAt time.Time      `json:"createdAt"`
}

func (n *Notification) BeforeCreate(tx *gorm.DB) error {
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	return nil
}

type User struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Username      string         `gorm:"uniqueIndex;not null" json:"username"`
	PasswordHash  string         `gorm:"not null" json:"-"`
	Name          string         `gorm:"not null" json:"name"`
	Role          string         `gorm:"not null" json:"role"`
	Department    string         `json:"department"`
	LoginAttempts int            `gorm:"default:0" json:"loginAttempts"`
	LockedUntil   *time.Time     `json:"lockedUntil,omitempty"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type UserContext struct {
	UserID     string `json:"userId"`
	Username   string `json:"username"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	Department string `json:"department"`
}

const (
	RoleHR            = "hr"
	RoleInterviewer   = "interviewer"
	RoleManager       = "manager"
	ContextKeyUser    = "user"
)

func IsHR(role string) bool {
	return role == RoleHR
}

func IsInterviewer(role string) bool {
	return role == RoleInterviewer
}

func IsManager(role string) bool {
	return role == RoleManager
}
