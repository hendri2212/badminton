package services

import (
	"errors"
	"strings"

	"badminton-tracker/internal/models"
	"badminton-tracker/internal/repositories"
)

var ErrValidation = errors.New("validation error")

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}

type MemberService struct {
	repo           *repositories.MemberRepository
	attendanceRepo *repositories.AttendanceRepository
}

func NewMemberService(repo *repositories.MemberRepository, attendanceRepo *repositories.AttendanceRepository) *MemberService {
	return &MemberService{repo: repo, attendanceRepo: attendanceRepo}
}

func (s *MemberService) List(activeOnly bool, search string) ([]models.Member, error) {
	return s.repo.FindAll(activeOnly, strings.TrimSpace(search))
}

func (s *MemberService) GetByID(id int64) (*models.Member, error) {
	return s.repo.FindByID(id)
}

func (s *MemberService) Create(req models.CreateMemberRequest) (*models.Member, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Phone = strings.TrimSpace(req.Phone)
	req.SkillLevel = normalizeSkillLevel(req.SkillLevel)

	if req.Name == "" {
		return nil, ValidationError{Message: "Nama anggota wajib diisi"}
	}
	return s.repo.Create(req)
}

func (s *MemberService) Update(id int64, req models.UpdateMemberRequest) (*models.Member, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = existing.Name
	}
	phone := strings.TrimSpace(req.Phone)
	skill := existing.SkillLevel
	if strings.TrimSpace(req.SkillLevel) != "" {
		skill = normalizeSkillLevel(req.SkillLevel)
	}
	isActive := existing.IsActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	return s.repo.Update(id, name, phone, skill, isActive)
}

func (s *MemberService) Delete(id int64) error {
	return s.repo.Delete(id)
}

func (s *MemberService) SettleArrears(memberID int64) (int64, error) {
	if _, err := s.repo.FindByID(memberID); err != nil {
		return 0, err
	}
	return s.attendanceRepo.MarkMemberAllPaid(memberID)
}

func normalizeSkillLevel(level string) string {
	switch strings.TrimSpace(level) {
	case "Pemula", "Menengah", "Mahir":
		return strings.TrimSpace(level)
	default:
		return "Menengah"
	}
}
