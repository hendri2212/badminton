package models

type Member struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Phone           string `json:"phone"`
	SkillLevel      string `json:"skill_level"`
	IsActive        bool   `json:"is_active"`
	TotalAttendance int    `json:"total_attendance"`
	UnpaidTotal     int    `json:"unpaid_total"`
	UnpaidCount     int    `json:"unpaid_count"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type CreateMemberRequest struct {
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	SkillLevel string `json:"skill_level"`
}

type UpdateMemberRequest struct {
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	SkillLevel string `json:"skill_level"`
	IsActive   *bool  `json:"is_active"`
}
