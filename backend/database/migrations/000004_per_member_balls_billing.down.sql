ALTER TABLE training_sessions ADD COLUMN billing_mode TEXT NOT NULL DEFAULT 'split_cock' CHECK (billing_mode IN ('fixed', 'split_cock'));
ALTER TABLE training_sessions ADD COLUMN fixed_fee INTEGER NOT NULL DEFAULT 15000 CHECK (fixed_fee >= 0);
ALTER TABLE training_sessions ADD COLUMN shuttlecock_used INTEGER NOT NULL DEFAULT 0 CHECK (shuttlecock_used >= 0);

ALTER TABLE attendances DROP COLUMN balls_used;
