package repositories

import (
	"database/sql"
	"errors"

	"badminton-tracker/internal/models"
)

var ErrNotFound = errors.New("record not found")

type MemberRepository struct {
	db *sql.DB
}

func NewMemberRepository(db *sql.DB) *MemberRepository {
	return &MemberRepository{db: db}
}

func (r *MemberRepository) FindAll(activeOnly bool, search string) ([]models.Member, error) {
	query := `
		SELECT
			m.id,
			m.name,
			m.phone,
			m.skill_level,
			m.is_active,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN 1 ELSE 0 END), 0) AS total_attendance,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'unpaid' THEN a.fee_amount ELSE 0 END), 0) AS unpaid_total,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'unpaid' THEN 1 ELSE 0 END), 0) AS unpaid_count,
			m.created_at,
			m.updated_at
		FROM members m
		LEFT JOIN attendances a ON a.member_id = m.id
		WHERE 1=1
	`
	var args []any
	if activeOnly {
		query += ` AND m.is_active = 1`
	}
	if search != "" {
		query += ` AND (LOWER(m.name) LIKE LOWER(?) OR m.phone LIKE ?)`
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern)
	}
	query += ` GROUP BY m.id ORDER BY m.is_active DESC, m.name ASC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]models.Member, 0)
	for rows.Next() {
		var m models.Member
		var activeInt int
		if err := rows.Scan(
			&m.ID, &m.Name, &m.Phone, &m.SkillLevel, &activeInt,
			&m.TotalAttendance, &m.UnpaidTotal, &m.UnpaidCount,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		m.IsActive = activeInt == 1
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *MemberRepository) FindByID(id int64) (*models.Member, error) {
	query := `
		SELECT
			m.id,
			m.name,
			m.phone,
			m.skill_level,
			m.is_active,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN 1 ELSE 0 END), 0) AS total_attendance,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'unpaid' THEN a.fee_amount ELSE 0 END), 0) AS unpaid_total,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'unpaid' THEN 1 ELSE 0 END), 0) AS unpaid_count,
			m.created_at,
			m.updated_at
		FROM members m
		LEFT JOIN attendances a ON a.member_id = m.id
		WHERE m.id = ?
		GROUP BY m.id
	`
	var m models.Member
	var activeInt int
	err := r.db.QueryRow(query, id).Scan(
		&m.ID, &m.Name, &m.Phone, &m.SkillLevel, &activeInt,
		&m.TotalAttendance, &m.UnpaidTotal, &m.UnpaidCount,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	m.IsActive = activeInt == 1
	return &m, nil
}

func (r *MemberRepository) Create(req models.CreateMemberRequest) (*models.Member, error) {
	res, err := r.db.Exec(
		`INSERT INTO members (name, phone, skill_level, is_active) VALUES (?, ?, ?, 1)`,
		req.Name, req.Phone, req.SkillLevel,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.FindByID(id)
}

func (r *MemberRepository) Update(id int64, name, phone, skillLevel string, isActive bool) (*models.Member, error) {
	activeInt := 0
	if isActive {
		activeInt = 1
	}
	res, err := r.db.Exec(`
		UPDATE members
		SET name = ?, phone = ?, skill_level = ?, is_active = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		name, phone, skillLevel, activeInt, id,
	)
	if err != nil {
		return nil, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, ErrNotFound
	}
	return r.FindByID(id)
}

func (r *MemberRepository) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM members WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MemberRepository) CountActive() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM members WHERE is_active = 1`).Scan(&count)
	return count, err
}
