CREATE TABLE IF NOT EXISTS training_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    session_date TEXT NOT NULL,
    location TEXT NOT NULL DEFAULT '',
    billing_mode TEXT NOT NULL DEFAULT 'split_cock' CHECK (billing_mode IN ('fixed', 'split_cock')),
    fixed_fee INTEGER NOT NULL DEFAULT 15000 CHECK (fixed_fee >= 0),
    shuttlecock_used INTEGER NOT NULL DEFAULT 0 CHECK (shuttlecock_used >= 0),
    shuttlecock_price INTEGER NOT NULL DEFAULT 15000 CHECK (shuttlecock_price >= 0),
    notes TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sessions_date ON training_sessions(session_date DESC);
