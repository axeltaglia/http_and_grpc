CREATE TABLE IF NOT EXISTS jobs (
    id         SERIAL PRIMARY KEY,
    status     TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);