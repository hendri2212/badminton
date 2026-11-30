package models

type AttendanceItem struct {
	ID            int64   `json:"id"`
	SessionID     int64   `json:"session_id"`
	MemberID      int64   `json:"member_id"`
	MemberName    string  `json:"member_name"`
	MemberPhone   string  `json:"member_phone"`
	SkillLevel    string  `json:"skill_level"`
	IsPresent     bool    `json:"is_present"`
	BallsUsed     int     `json:"balls_used"`
	FeeAmount     int     `json:"fee_amount"`
	PaymentStatus string  `json:"payment_status"` // "unpaid" | "paid"
	PaidAt        *string `json:"paid_at"`
	Notes         string  `json:"notes"`
}

type ToggleAttendanceRequest struct {
	MemberID  int64 `json:"member_id"`
	IsPresent bool  `json:"is_present"`
	BallsUsed *int  `json:"balls_used"`
}

type UpdateAttendanceRequest struct {
	BallsUsed     *int    `json:"balls_used"`
	FeeAmount     *int    `json:"fee_amount"`
	PaymentStatus *string `json:"payment_status"`
	Notes         *string `json:"notes"`
}

type MemberArrears struct {
	MemberID    int64  `json:"member_id"`
	MemberName  string `json:"member_name"`
	MemberPhone string `json:"member_phone"`
	UnpaidCount int    `json:"unpaid_count"`
	UnpaidTotal int    `json:"unpaid_total"`
}

type MemberAttendanceStat struct {
	MemberID        int64  `json:"member_id"`
	MemberName      string `json:"member_name"`
	AttendanceCount int    `json:"attendance_count"`
	TotalBallsUsed  int    `json:"total_balls_used"`
}

type DashboardSummary struct {
	ActiveMembers    int                    `json:"active_members"`
	TotalSessions    int                    `json:"total_sessions"`
	TotalCollected   int                    `json:"total_collected"`
	TotalUnpaid      int                    `json:"total_unpaid"`
	RecentSessions   []TrainingSession      `json:"recent_sessions"`
	MemberArrears    []MemberArrears        `json:"member_arrears"`
	MemberAttendance []MemberAttendanceStat `json:"member_attendance"`
}
