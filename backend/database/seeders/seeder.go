package seeders

import (
	"database/sql"
	"fmt"
	"time"
)

func Seed(db *sql.DB) (bool, error) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM members`).Scan(&count); err != nil {
		return false, fmt.Errorf("check existing members: %w", err)
	}
	if count > 0 {
		return false, nil
	}

	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	members := []struct {
		name  string
		phone string
		level string
	}{
		{"Andi Pratama", "081234567801", "Mahir"},
		{"Budi Santoso", "081234567802", "Menengah"},
		{"Citra Lestari", "081234567803", "Menengah"},
		{"Dimas Saputra", "081234567804", "Mahir"},
		{"Eka Wijaya", "081234567805", "Pemula"},
		{"Fajar Nugroho", "081234567806", "Menengah"},
		{"Gita Permata", "081234567807", "Pemula"},
		{"Hendra Kusuma", "081234567808", "Mahir"},
	}

	memberIDs := make([]int64, 0, len(members))
	for _, m := range members {
		res, execErr := tx.Exec(
			`INSERT INTO members (name, phone, skill_level, is_active) VALUES (?, ?, ?, 1)`,
			m.name, m.phone, m.level,
		)
		if execErr != nil {
			err = execErr
			return false, fmt.Errorf("insert member %s: %w", m.name, err)
		}
		id, _ := res.LastInsertId()
		memberIDs = append(memberIDs, id)
	}

	now := time.Now()
	s1Date := now.AddDate(0, 0, -7).Format("2006-01-02")
	s2Date := now.AddDate(0, 0, -2).Format("2006-01-02")
	s3Date := now.Format("2006-01-02")

	// Sesi 1: Harga per bola Rp 5.000 (tiap pemain pakai jumlah bola berbeda)
	res1, err := tx.Exec(`
		INSERT INTO training_sessions (title, session_date, location, shuttlecock_price, notes)
		VALUES (?, ?, ?, 5000, ?)`,
		"Latihan Rutin Selasa", s1Date, "GOR Smash Jaya - Lap 1 & 2", "Bola JP Gold, tarif Rp 5.000 / bola per pemain",
	)
	if err != nil {
		return false, fmt.Errorf("insert session 1: %w", err)
	}
	s1ID, _ := res1.LastInsertId()

	// Sesi 2: Harga per bola Rp 6.000
	res2, err := tx.Exec(`
		INSERT INTO training_sessions (title, session_date, location, shuttlecock_price, notes)
		VALUES (?, ?, ?, 6000, ?)`,
		"Latihan Kamis Malam", s2Date, "GOR Cendrawasih - Lap 3", "Bola Yonex Aerosensa, tarif Rp 6.000 / bola",
	)
	if err != nil {
		return false, fmt.Errorf("insert session 2: %w", err)
	}
	s2ID, _ := res2.LastInsertId()

	// Sesi 3: Sesi hari ini - Rp 5.000 / bola
	res3, err := tx.Exec(`
		INSERT INTO training_sessions (title, session_date, location, shuttlecock_price, notes)
		VALUES (?, ?, ?, 5000, ?)`,
		"Latihan Sparring Akhir Pekan", s3Date, "GOR Smash Jaya - Lap 2", "Hitung iuran sesuai jumlah bola yang dipakai tiap pemain",
	)
	if err != nil {
		return false, fmt.Errorf("insert session 3: %w", err)
	}
	s3ID, _ := res3.LastInsertId()

	type seedAtt struct {
		memberIdx int
		ballsUsed int
		paid      bool
	}

	insertAttendances := func(sessionID int64, pricePerBall int, paidAtStr string, list []seedAtt) error {
		for _, item := range list {
			status := "unpaid"
			var paidAt any = nil
			if item.paid {
				status = "paid"
				paidAt = paidAtStr
			}
			fee := item.ballsUsed * pricePerBall
			if _, execErr := tx.Exec(`
				INSERT INTO attendances (session_id, member_id, is_present, balls_used, fee_amount, payment_status, paid_at)
				VALUES (?, ?, 1, ?, ?, ?, ?)`,
				sessionID, memberIDs[item.memberIdx], item.ballsUsed, fee, status, paidAt,
			); execErr != nil {
				return execErr
			}
		}
		return nil
	}

	if err = insertAttendances(s1ID, 5000, now.AddDate(0, 0, -6).Format(time.RFC3339), []seedAtt{
		{0, 5, true},  // Andi: 5 bola = Rp 25.000
		{1, 3, true},  // Budi: 3 bola = Rp 15.000
		{2, 4, true},  // Citra: 4 bola = Rp 20.000
		{3, 6, true},  // Dimas: 6 bola = Rp 30.000
		{4, 2, true},  // Eka: 2 bola = Rp 10.000
		{5, 4, false}, // Fajar: 4 bola = Rp 20.000 (belum bayar)
	}); err != nil {
		return false, fmt.Errorf("insert attendance s1: %w", err)
	}

	if err = insertAttendances(s2ID, 6000, now.AddDate(0, 0, -1).Format(time.RFC3339), []seedAtt{
		{0, 4, true},  // Andi: 4 bola = Rp 24.000
		{1, 3, true},  // Budi: 3 bola = Rp 18.000
		{3, 5, true},  // Dimas: 5 bola = Rp 30.000
		{6, 2, false}, // Gita: 2 bola = Rp 12.000 (belum bayar)
		{7, 4, false}, // Hendra: 4 bola = Rp 24.000 (belum bayar)
	}); err != nil {
		return false, fmt.Errorf("insert attendance s2: %w", err)
	}

	if err = insertAttendances(s3ID, 5000, now.Format(time.RFC3339), []seedAtt{
		{0, 4, true},  // Andi: 4 bola = Rp 20.000
		{2, 3, true},  // Citra: 3 bola = Rp 15.000
		{3, 5, false}, // Dimas: 5 bola = Rp 25.000 (belum bayar)
		{4, 2, false}, // Eka: 2 bola = Rp 10.000 (belum bayar)
		{7, 3, false}, // Hendra: 3 bola = Rp 15.000 (belum bayar)
	}); err != nil {
		return false, fmt.Errorf("insert attendance s3: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return false, err
	}

	return true, nil
}
