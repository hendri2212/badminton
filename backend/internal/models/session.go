package models

type TrainingSession struct {
	ID               int64  `json:"id"`
	Title            string `json:"title"`
	SessionDate      string `json:"session_date"`
	Location         string `json:"location"`
	ShuttlecockPrice int    `json:"shuttlecock_price"`
	TotalBallsUsed   int    `json:"total_balls_used"`
	TotalFee         int    `json:"total_fee"`
	PresentCount     int    `json:"present_count"`
	PaidCount        int    `json:"paid_count"`
	TotalCollected   int    `json:"total_collected"`
	TotalUnpaid      int    `json:"total_unpaid"`
	Notes            string `json:"notes"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

type CreateSessionRequest struct {
	Title            string `json:"title"`
	SessionDate      string `json:"session_date"`
	Location         string `json:"location"`
	ShuttlecockPrice int    `json:"shuttlecock_price"`
	Notes            string `json:"notes"`
}

type UpdateSessionRequest struct {
	Title            string `json:"title"`
	SessionDate      string `json:"session_date"`
	Location         string `json:"location"`
	ShuttlecockPrice int    `json:"shuttlecock_price"`
	Notes            string `json:"notes"`
	RecalculateFees  bool   `json:"recalculate_fees"`
}

type SessionDetailResponse struct {
	Session     TrainingSession  `json:"session"`
	Attendances []AttendanceItem `json:"attendances"`
}
