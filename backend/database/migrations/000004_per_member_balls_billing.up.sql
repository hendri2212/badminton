-- Refactor skema iuran: setiap pemain memiliki jumlah bola (balls_used) masing-masing
ALTER TABLE attendances ADD COLUMN balls_used INTEGER NOT NULL DEFAULT 0 CHECK (balls_used >= 0);

-- Hapus kolom skema lama (flat / split_cock global) di training_sessions
ALTER TABLE training_sessions DROP COLUMN billing_mode;
ALTER TABLE training_sessions DROP COLUMN fixed_fee;
ALTER TABLE training_sessions DROP COLUMN shuttlecock_used;
