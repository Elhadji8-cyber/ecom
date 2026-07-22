package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID        primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	FirstName string             `json:"first_name" bson:"first_name"`
	LastName  string             `json:"last_name" bson:"last_name"`
	Email     string             `json:"email" bson:"email"`
}

type Company struct {
	ID             primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	CompanyName    string             `json:"company_name" bson:"company_name"`
	CompanyType    string             `json:"company_type" bson:"company_type"`
	Description    string             `json:"description" bson:"description"`
	LogoURL        string             `json:"logo_url" bson:"logo_url"`
	CoverImageURL  string             `json:"cover_image_url" bson:"cover_image_url"`
	Industry       string             `json:"industry" bson:"industry"`
	Location       string             `json:"location" bson:"location"`
	OwnerID        primitive.ObjectID `json:"owner_id" bson:"owner_id"`
	Members        []CompanyMember    `json:"members" bson:"members"`
	WebsiteURL     string             `json:"website_url" bson:"website_url"`
	FollowersCount int64              `json:"followers_count" bson:"followers_count"`
	EmployeesCount int64              `json:"employees_count" bson:"employees_count"`
	CreatedAt      time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at" bson:"updated_at"`
	IsDeleted      bool               `json:"is_deleted" bson:"is_deleted"`
}

type CompanyWorkspace struct {
	CompanyID        primitive.ObjectID `bson:"company_id" json:"company_id"`
	SubscriptionPlan string             `json:"subscription_plan" bson:"subscription_plan"`
	StorageLimit     int64              `json:"storage_limit" bson:"storage_limit"`
	StorageUsed      int64              `json:"storage_used" bson:"storage_used"`
	MemberLimit      int                `json:"member_limit" bson:"member_limit"`
	MemberCount      int                `json:"member_count" bson:"member_count"`
	ProjectLimit     int                `json:"project_limit" bson:"project_limit"`
	ProjectCount     int                `json:"project_count" bson:"project_count"`
	MaxFIleSize      int64              `json:"max_file_size" bson:"max_file_size"`
	PYWLimit         int                `json:"pyw_limit" bson:"pyw_limit"`
	PYWCount         int                `json:"pyw_count" bson:"pyw_count"`
	IsTrial          bool               `json:"is_trial" bson:"is_trial"`
	TrialEndDate     time.Time          `json:"trial_end_date" bson:"trial_end_date"`
	IsActive         bool               `json:"is_active" bson:"is_active"`
	CreatedAt        time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at" bson:"updated_at"`
	IsDeleted        bool               `json:"isDeleted" bson:"isDeleted"`
	DeletedAt        time.Time          `json:"deleteAt" bson:"deleteAt"`
}

type CompanyMember struct {
	UserID            primitive.ObjectID `bson:"user_id" json:"user_id"`
	CompanyID         primitive.ObjectID `bson:"company_id" json:"company_id"`
	Role              string             `bson:"role" json:"role"`
	JobTitle          string             `bson:"job_title" json:"job_title"`
	EmploymentStatus  string             `bson:"employment_status" json:"employment_status"`
	AddedAt           time.Time          `bson:"added_at" json:"added_at"`
	AddedBy           primitive.ObjectID `bson:"added_by" json:"added_by"`
	IsActive          bool               `bson:"is_active" json:"is_active"`
	CanUpload         bool               `bson:"can_upload" json:"can_upload"`
	CanPostPYW        bool               `bson:"can_post_pyw" json:"can_post_pyw"`
	CanManageProjects bool               `bson:"can_manage_projects" json:"can_manage_projects"`
	CanManageMembers  bool               `bson:"can_manage_members" json:"can_manage_members"`
	CanInviteMembers  bool               `bson:"can_invite_members" json:"can_invite_members"`
	CanManagePYW      bool               `bson:"can_manage_pyw" json:"can_manage_pyw"`
}

type CompanyFollower struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	CompanyID  primitive.ObjectID `bson:"company_id" json:"company_id"`
	UserID     primitive.ObjectID `bson:"user_id" json:"user_id"`
	FollowedAt time.Time          `bson:"followed_at" json:"followed_at"`
}

type JobOffer struct {
	ID                  primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	CompanyID           primitive.ObjectID `json:"company_id" bson:"company_id"`
	Title               string             `json:"title" bson:"title"`
	Description         string             `json:"description" bson:"description"`
	Requirements        []string           `json:"requirements" bson:"requirements"`
	Skills              []string           `json:"skills" bson:"skills"`
	ExperienceLevel     string             `json:"experience_level" bson:"experience_level"`
	Location            string             `json:"location" bson:"location"`
	EmploymentType      string             `json:"employment_type" bson:"employment_type"` // e.g., "Full-time", "Part-time", "Contract", "Freelance"
	OfferType           string             `json:"offer_type" bson:"offer_type"`           // "JOB" or "FREELANCE"
	SalaryMin           float64            `json:"salary_min" bson:"salary_min"`
	SalaryMax           float64            `json:"salary_max" bson:"salary_max"`
	SalaryCurrency      string             `json:"salary_currency" bson:"salary_currency"`
	BudgetMin           float64            `json:"budget_min,omitempty" bson:"budget_min,omitempty"`
	BudgetMax           float64            `json:"budget_max,omitempty" bson:"budget_max,omitempty"`
	BudgetCurrency      string             `json:"budget_currency,omitempty" bson:"budget_currency,omitempty"`
	ProjectDuration     string             `json:"project_duration,omitempty" bson:"project_duration,omitempty"`
	Remote              bool               `json:"remote" bson:"remote"`
	ViewCount           int64              `json:"view_count" bson:"view_count"`
	ApplicationCount    int64              `json:"application_count" bson:"application_count"`
	ApplicationDeadline time.Time          `json:"application_deadline" bson:"application_deadline"`
	PostedDate          time.Time          `json:"posted_date" bson:"posted_date"`
	UpdatedAt           time.Time          `json:"updated_at" bson:"updated_at"`
	IsActive            bool               `json:"is_active" bson:"is_active"`
}

type ApplicationStatus string

const (
	StatusPending  ApplicationStatus = "Pending"
	StatusReviewed ApplicationStatus = "Reviewed"
	StatusAccepted ApplicationStatus = "Accepted"
	StatusRejected ApplicationStatus = "Rejected"
)

type JobApplication struct {
	ID              primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	JobID           primitive.ObjectID `json:"job_id" bson:"job_id"`
	UserID          primitive.ObjectID `json:"user_id" bson:"user_id"`
	ApplicationType string             `json:"application_type" bson:"application_type"` // "JOB" or "FREELANCE"
	ApplicationDate time.Time          `json:"application_date" bson:"application_date"`
	Status          ApplicationStatus  `json:"status" bson:"status"` // e.g., "Pending", "Reviewed", "Accepted", "Rejected"
	RecruiterNote   string             `json:"recruiter_note,omitempty" bson:"recruiter_note,omitempty"`
	Seen            bool               `json:"seen" bson:"seen"`
	ResumeURL       string             `json:"resume_url,omitempty" bson:"resume_url,omitempty"`
	CoverLetterURL  string             `json:"cover_letter_url,omitempty" bson:"cover_letter_url,omitempty"`
	Proposal        string             `json:"proposal,omitempty" bson:"proposal,omitempty"`
	ExpectedRate    float64            `json:"expected_rate,omitempty" bson:"expected_rate,omitempty"`
	RateCurrency    string             `json:"rate_currency,omitempty" bson:"rate_currency,omitempty"`
	Availability    string             `json:"availability,omitempty" bson:"availability,omitempty"`
	PortfolioURL    string             `json:"portfolio_url,omitempty" bson:"portfolio_url,omitempty"`
	CreatedAt       time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at" bson:"updated_at"`
}
