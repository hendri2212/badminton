package repositories

import (
	"database/sql"
	"errors"
	"time"

	"badminton-tracker/internal/models"
)

type AttendanceRepository struct {
	db *sql.DB
}

func NewAttendanceRepository(db *sql.DB) *AttendanceRepository {
	return &AttendanceRepository{db: db}
}

func (r *AttendanceRepository) FindBySessionID(sessionID int64) ([]models.AttendanceItem, error) {
	query := `
		SELECT
			a.id,
			a.session_id,
			a.member_id,
			m.name,
			m.phone,
			m.skill_level,
			a.is_present,
			a.balls_used,
			a.fee_amount,
			a.payment_status,
			a.paid_at,
			a.notes
		FROM attendances a
		INNER JOIN members m ON m.id = a.member_id
		WHERE a.session_id = ?
		ORDER BY a.payment_status ASC, m.name ASC
	`
	rows, err := r.db.Query(query, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.AttendanceItem, 0)
	for rows.Next() {
		var item models.AttendanceItem
		var presentInt int
		var paidAt sql.NullString
		if err := rows.Scan(
			&item.ID, &item.SessionID, &item.MemberID,
			&item.MemberName, &item.MemberPhone, &item.SkillLevel,
			&presentInt, &item.BallsUsed, &item.FeeAmount, &item.PaymentStatus,
			&paidAt, &item.Notes,
		); err != nil {
			return nil, err
		}
		item.IsPresent = presentInt == 1
		if paidAt.Valid {
			val := paidAt.String
			item.PaidAt = &val
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *AttendanceRepository) FindByID(id int64) (*models.AttendanceItem, error) {
	query := `
		SELECT
			a.id,
			a.session_id,
			a.member_id,
			m.name,
			m.phone,
			m.skill_level,
			a.is_present,
			a.balls_used,
			a.fee_amount,
			a.payment_status,
			a.paid_at,
			a.notes
		FROM attendances a
		INNER JOIN members m ON m.id = a.member_id
		WHERE a.id = ?
	`
	var item models.AttendanceItem
	var presentInt int
	var paidAt sql.NullString
	err := r.db.QueryRow(query, id).Scan(
		&item.ID, &item.SessionID, &item.MemberID,
		&item.MemberName, &item.MemberPhone, &item.SkillLevel,
		&presentInt, &item.BallsUsed, &item.FeeAmount, &item.PaymentStatus,
		&paidAt, &item.Notes,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	item.IsPresent = presentInt == 1
	if paidAt.Valid {
		val := paidAt.String
		item.PaidAt = &val
	}
	return &item, nil
}

func (r *AttendanceRepository) UpsertPresent(sessionID, memberID int64, ballsUsed, feeAmount int) error {
	_, err := r.db.Exec(`
		INSERT INTO attendances (session_id, member_id, is_present, balls_used, fee_amount, payment_status)
		VALUES (?, ?, 1, ?, ?, 'unpaid')
		ON CONFLICT(session_id, member_id) DO UPDATE SET
			is_present = 1,
			updated_at = CURRENT_TIMESTAMP`,
		sessionID, memberID, ballsUsed, feeAmount,
	)
	return err
}

func (r *AttendanceRepository) RemoveBySessionAndMember(sessionID, memberID int64) error {
	_, err := r.db.Exec(`DELETE FROM attendances WHERE session_id = ? AND member_id = ?`, sessionID, memberID)
	return err
}

func (r *AttendanceRepository) RecalculateSessionFeesByPrice(sessionID int64, pricePerBall int) error {
	_, err := r.db.Exec(`
		UPDATE attendances
		SET fee_amount = balls_used * ?, updated_at = CURRENT_TIMESTAMP
		WHERE session_id = ? AND is_present = 1`,
		pricePerBall, sessionID,
	)
	return err
}

func (r *AttendanceRepository) Update(id int64, ballsUsed, feeAmount int, paymentStatus, notes string) (*models.AttendanceItem, error) {
	var paidAt any
	if paymentStatus == "paid" {
		paidAt = time.Now().Format(time.RFC3339)
	} else {
		paidAt = nil
	}
	res, err := r.db.Exec(`
		UPDATE attendances
		SET balls_used = ?, fee_amount = ?, payment_status = ?, paid_at = ?, notes = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		ballsUsed, feeAmount, paymentStatus, paidAt, notes, id,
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

func (r *AttendanceRepository) MarkMemberAllPaid(memberID int64) (int64, error) {
	res, err := r.db.Exec(`
		UPDATE attendances
		SET payment_status = 'paid', paid_at = ?, updated_at = CURRENT_TIMESTAMP
		WHERE member_id = ? AND is_present = 1 AND payment_status = 'unpaid'`,
		time.Now().Format(time.RFC3339), memberID,
	)
	if err != nil {
		return 0, err
	}
	affected, _ := res.RowsAffected()
	return affected, nil
}

func (r *AttendanceRepository) GetFinancialTotals() (collected int, unpaid int, err error) {
	err = r.db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN is_present = 1 AND payment_status = 'paid' THEN fee_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN is_present = 1 AND payment_status = 'unpaid' THEN fee_amount ELSE 0 END), 0)
		FROM attendances
	`).Scan(&collected, &unpaid)
	return collected, unpaid, err
}

func (r *AttendanceRepository) GetMemberArrears() ([]models.MemberArrears, error) {
	rows, err := r.db.Query(`
		SELECT
			m.id,
			m.name,
			m.phone,
			COUNT(a.id) AS unpaid_count,
			COALESCE(SUM(a.fee_amount), 0) AS unpaid_total
		FROM attendances a
		INNER JOIN members m ON m.id = a.member_id
		WHERE a.is_present = 1 AND a.payment_status = 'unpaid' AND a.fee_amount > 0
		GROUP BY m.id
		ORDER BY unpaid_total DESC, m.name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]models.MemberArrears, 0)
	for rows.Next() {
		var item models.MemberArrears
		if err := rows.Scan(&item.MemberID, &item.MemberName, &item.MemberPhone, &item.UnpaidCount, &item.UnpaidTotal); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *AttendanceRepository) GetMemberAttendanceStats(limit int) ([]models.MemberAttendanceStat, error) {
	query := `
		SELECT
			m.id,
			m.name,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN 1 ELSE 0 END), 0) AS attendance_count,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN a.balls_used ELSE 0 END), 0) AS total_balls_used
		FROM members m
		LEFT JOIN attendances a ON a.member_id = m.id
		WHERE m.is_active = 1
		GROUP BY m.id
		ORDER BY attendance_count DESC, total_balls_used DESC, m.name ASC
	`
	var args []any
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make([]models.MemberAttendanceStat, 0)
	for rows.Next() {
		var s models.MemberAttendanceStat
		if err := rows.Scan(&s.MemberID, &s.MemberName, &s.AttendanceCount, &s.TotalBallsUsed); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}
