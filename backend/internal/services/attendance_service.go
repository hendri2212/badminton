package services

import (
	"badminton-tracker/internal/models"
	"badminton-tracker/internal/repositories"
)

type AttendanceService struct {
	sessionRepo    *repositories.SessionRepository
	memberRepo     *repositories.MemberRepository
	attendanceRepo *repositories.AttendanceRepository
}

func NewAttendanceService(
	sessionRepo *repositories.SessionRepository,
	memberRepo *repositories.MemberRepository,
	attendanceRepo *repositories.AttendanceRepository,
) *AttendanceService {
	return &AttendanceService{
		sessionRepo:    sessionRepo,
		memberRepo:     memberRepo,
		attendanceRepo: attendanceRepo,
	}
}

func (s *AttendanceService) TogglePresence(sessionID int64, req models.ToggleAttendanceRequest) (*models.SessionDetailResponse, error) {
	session, err := s.sessionRepo.FindByID(sessionID)
	if err != nil {
		return nil, err
	}
	if _, err := s.memberRepo.FindByID(req.MemberID); err != nil {
		return nil, err
	}

	if req.IsPresent {
		balls := 1
		if req.BallsUsed != nil && *req.BallsUsed >= 0 {
			balls = *req.BallsUsed
		}
		initialFee := balls * session.ShuttlecockPrice
		if err := s.attendanceRepo.UpsertPresent(sessionID, req.MemberID, balls, initialFee); err != nil {
			return nil, err
		}
	} else {
		if err := s.attendanceRepo.RemoveBySessionAndMember(sessionID, req.MemberID); err != nil {
			return nil, err
		}
	}

	updatedSession, err := s.sessionRepo.FindByID(sessionID)
	if err != nil {
		return nil, err
	}
	attendances, err := s.attendanceRepo.FindBySessionID(sessionID)
	if err != nil {
		return nil, err
	}

	return &models.SessionDetailResponse{
		Session:     *updatedSession,
		Attendances: attendances,
	}, nil
}

func (s *AttendanceService) UpdateAttendance(id int64, req models.UpdateAttendanceRequest) (*models.AttendanceItem, error) {
	existing, err := s.attendanceRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	ballsUsed := existing.BallsUsed
	feeAmount := existing.FeeAmount

	if req.BallsUsed != nil {
		if *req.BallsUsed < 0 {
			return nil, ValidationError{Message: "Jumlah bola tidak boleh negatif"}
		}
		ballsUsed = *req.BallsUsed
		// Automatically calculate fee from balls_used * session.shuttlecock_price unless explicit fee_amount is provided
		if req.FeeAmount == nil {
			session, err := s.sessionRepo.FindByID(existing.SessionID)
			if err != nil {
				return nil, err
			}
			feeAmount = ballsUsed * session.ShuttlecockPrice
		}
	}

	if req.FeeAmount != nil {
		if *req.FeeAmount < 0 {
			return nil, ValidationError{Message: "Nominal iuran tidak boleh negatif"}
		}
		feeAmount = *req.FeeAmount
	}

	paymentStatus := existing.PaymentStatus
	if req.PaymentStatus != nil {
		if *req.PaymentStatus != "paid" && *req.PaymentStatus != "unpaid" {
			return nil, ValidationError{Message: "Status pembayaran harus 'paid' atau 'unpaid'"}
		}
		paymentStatus = *req.PaymentStatus
	}

	notes := existing.Notes
	if req.Notes != nil {
		notes = *req.Notes
	}

	return s.attendanceRepo.Update(id, ballsUsed, feeAmount, paymentStatus, notes)
}

func (s *AttendanceService) GetDashboardSummary() (*models.DashboardSummary, error) {
	activeMembers, err := s.memberRepo.CountActive()
	if err != nil {
		return nil, err
	}
	totalSessions, err := s.sessionRepo.CountAll()
	if err != nil {
		return nil, err
	}
	collected, unpaid, err := s.attendanceRepo.GetFinancialTotals()
	if err != nil {
		return nil, err
	}
	recentSessions, err := s.sessionRepo.FindAll(6)
	if err != nil {
		return nil, err
	}
	arrears, err := s.attendanceRepo.GetMemberArrears()
	if err != nil {
		return nil, err
	}
	memberStats, err := s.attendanceRepo.GetMemberAttendanceStats(6)
	if err != nil {
		return nil, err
	}

	return &models.DashboardSummary{
		ActiveMembers:    activeMembers,
		TotalSessions:    totalSessions,
		TotalCollected:   collected,
		TotalUnpaid:      unpaid,
		RecentSessions:   recentSessions,
		MemberArrears:    arrears,
		MemberAttendance: memberStats,
	}, nil
}
