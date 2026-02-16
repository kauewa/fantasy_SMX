CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    firebase_uid TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pilots (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    number INTEGER NOT NULL,
    team TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS race_results (
    id UUID PRIMARY KEY,
    championship TEXT NOT NULL,
    stage_name TEXT NOT NULL,
    pilot_id UUID NOT NULL REFERENCES pilots(id),
    position INTEGER NOT NULL,
    points INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_scores (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    score INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pilots_number ON pilots(number);
CREATE INDEX IF NOT EXISTS idx_results_pilot ON race_results(pilot_id);
CREATE INDEX IF NOT EXISTS idx_scores_user ON user_scores(user_id);
