package services

import (
	"strings"
	"time"

	"badminton-tracker/internal/models"
	"badminton-tracker/internal/repositories"
)

type SessionService struct {
	sessionRepo    *repositories.SessionRepository
	attendanceRepo *repositories.AttendanceRepository
}

func NewSessionService(sessionRepo *repositories.SessionRepository, attendanceRepo *repositories.AttendanceRepository) *SessionService {
	return &SessionService{
		sessionRepo:    sessionRepo,
		attendanceRepo: attendanceRepo,
	}
}

func (s *SessionService) List() ([]models.TrainingSession, error) {
	return s.sessionRepo.FindAll(0)
}

func (s *SessionService) GetDetail(id int64) (*models.SessionDetailResponse, error) {
	session, err := s.sessionRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	attendances, err := s.attendanceRepo.FindBySessionID(id)
	if err != nil {
		return nil, err
	}
	return &models.SessionDetailResponse{
		Session:     *session,
		Attendances: attendances,
	}, nil
}

func (s *SessionService) Create(req models.CreateSessionRequest) (*models.TrainingSession, error) {
	req.Title = strings.TrimSpace(req.Title)
	req.Location = strings.TrimSpace(req.Location)
	req.Notes = strings.TrimSpace(req.Notes)
	req.SessionDate = strings.TrimSpace(req.SessionDate)

	if req.Title == "" {
		return nil, ValidationError{Message: "Judul sesi latihan wajib diisi"}
	}
	if req.SessionDate == "" {
		req.SessionDate = time.Now().Format("2006-01-02")
	}
	if req.ShuttlecockPrice < 0 {
		return nil, ValidationError{Message: "Harga per bola tidak boleh negatif"}
	}
	if req.ShuttlecockPrice == 0 {
		req.ShuttlecockPrice = 5000
	}

	return s.sessionRepo.Create(req)
}

func (s *SessionService) Update(id int64, req models.UpdateSessionRequest) (*models.SessionDetailResponse, error) {
	existing, err := s.sessionRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(req.Title) == "" {
		req.Title = existing.Title
	} else {
		req.Title = strings.TrimSpace(req.Title)
	}
	if strings.TrimSpace(req.SessionDate) == "" {
		req.SessionDate = existing.SessionDate
	}
	if req.ShuttlecockPrice < 0 {
		return nil, ValidationError{Message: "Harga per bola tidak boleh negatif"}
	}

	updated, err := s.sessionRepo.Update(id, req)
	if err != nil {
		return nil, err
	}

	if req.RecalculateFees {
		if err := s.attendanceRepo.RecalculateSessionFeesByPrice(id, updated.ShuttlecockPrice); err != nil {
			return nil, err
		}
	}

	return s.GetDetail(id)
}

func (s *SessionService) RecalculateFees(sessionID int64) (*models.SessionDetailResponse, error) {
	session, err := s.sessionRepo.FindByID(sessionID)
	if err != nil {
		return nil, err
	}
	if err := s.attendanceRepo.RecalculateSessionFeesByPrice(sessionID, session.ShuttlecockPrice); err != nil {
		return nil, err
	}
	return s.GetDetail(sessionID)
}

func (s *SessionService) Delete(id int64) error {
	return s.sessionRepo.Delete(id)
}
