package repositories

import (
	"database/sql"
	"errors"

	"badminton-tracker/internal/models"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) FindAll(limit int) ([]models.TrainingSession, error) {
	query := `
		SELECT
			s.id,
			s.title,
			s.session_date,
			s.location,
			s.shuttlecock_price,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN a.balls_used ELSE 0 END), 0) AS total_balls_used,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN a.fee_amount ELSE 0 END), 0) AS total_fee,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN 1 ELSE 0 END), 0) AS present_count,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'paid' THEN 1 ELSE 0 END), 0) AS paid_count,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'paid' THEN a.fee_amount ELSE 0 END), 0) AS total_collected,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'unpaid' THEN a.fee_amount ELSE 0 END), 0) AS total_unpaid,
			s.notes,
			s.created_at,
			s.updated_at
		FROM training_sessions s
		LEFT JOIN attendances a ON a.session_id = s.id
		GROUP BY s.id
		ORDER BY s.session_date DESC, s.id DESC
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

	sessions := make([]models.TrainingSession, 0)
	for rows.Next() {
		var s models.TrainingSession
		if err := rows.Scan(
			&s.ID, &s.Title, &s.SessionDate, &s.Location, &s.ShuttlecockPrice,
			&s.TotalBallsUsed, &s.TotalFee,
			&s.PresentCount, &s.PaidCount, &s.TotalCollected, &s.TotalUnpaid,
			&s.Notes, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func (r *SessionRepository) FindByID(id int64) (*models.TrainingSession, error) {
	query := `
		SELECT
			s.id,
			s.title,
			s.session_date,
			s.location,
			s.shuttlecock_price,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN a.balls_used ELSE 0 END), 0) AS total_balls_used,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN a.fee_amount ELSE 0 END), 0) AS total_fee,
			COALESCE(SUM(CASE WHEN a.is_present = 1 THEN 1 ELSE 0 END), 0) AS present_count,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'paid' THEN 1 ELSE 0 END), 0) AS paid_count,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'paid' THEN a.fee_amount ELSE 0 END), 0) AS total_collected,
			COALESCE(SUM(CASE WHEN a.is_present = 1 AND a.payment_status = 'unpaid' THEN a.fee_amount ELSE 0 END), 0) AS total_unpaid,
			s.notes,
			s.created_at,
			s.updated_at
		FROM training_sessions s
		LEFT JOIN attendances a ON a.session_id = s.id
		WHERE s.id = ?
		GROUP BY s.id
	`
	var s models.TrainingSession
	err := r.db.QueryRow(query, id).Scan(
		&s.ID, &s.Title, &s.SessionDate, &s.Location, &s.ShuttlecockPrice,
		&s.TotalBallsUsed, &s.TotalFee,
		&s.PresentCount, &s.PaidCount, &s.TotalCollected, &s.TotalUnpaid,
		&s.Notes, &s.CreatedAt, &s.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SessionRepository) Create(req models.CreateSessionRequest) (*models.TrainingSession, error) {
	res, err := r.db.Exec(`
		INSERT INTO training_sessions (title, session_date, location, shuttlecock_price, notes)
		VALUES (?, ?, ?, ?, ?)`,
		req.Title, req.SessionDate, req.Location, req.ShuttlecockPrice, req.Notes,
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

func (r *SessionRepository) Update(id int64, req models.UpdateSessionRequest) (*models.TrainingSession, error) {
	res, err := r.db.Exec(`
		UPDATE training_sessions
		SET title = ?, session_date = ?, location = ?, shuttlecock_price = ?, notes = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`,
		req.Title, req.SessionDate, req.Location, req.ShuttlecockPrice, req.Notes, id,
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

func (r *SessionRepository) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM training_sessions WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *SessionRepository) CountAll() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM training_sessions`).Scan(&count)
	return count, err
}
