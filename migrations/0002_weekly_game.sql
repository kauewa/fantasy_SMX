CREATE TABLE IF NOT EXISTS game_cycles (
    id UUID PRIMARY KEY,
    week_key TEXT UNIQUE NOT NULL,
    status TEXT NOT NULL,
    betting_open_at TIMESTAMPTZ NOT NULL,
    betting_close_at TIMESTAMPTZ NOT NULL,
    settled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS game_cycle_featured_pilots (
    cycle_id UUID NOT NULL REFERENCES game_cycles(id) ON DELETE CASCADE,
    slot INTEGER NOT NULL,
    pilot_id UUID NOT NULL REFERENCES pilots(id),
    PRIMARY KEY (cycle_id, slot),
    UNIQUE (cycle_id, pilot_id)
);

CREATE TABLE IF NOT EXISTS game1_predictions (
    cycle_id UUID NOT NULL REFERENCES game_cycles(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    pilot_id UUID NOT NULL REFERENCES pilots(id),
    predicted_position INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (cycle_id, user_id, pilot_id)
);

CREATE TABLE IF NOT EXISTS game2_predictions (
    cycle_id UUID NOT NULL REFERENCES game_cycles(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    category TEXT NOT NULL,
    predicted_position INTEGER NOT NULL,
    pilot_id UUID NOT NULL REFERENCES pilots(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (cycle_id, user_id, category, predicted_position),
    UNIQUE (cycle_id, user_id, category, pilot_id)
);

CREATE TABLE IF NOT EXISTS game3_predictions (
    cycle_id UUID NOT NULL REFERENCES game_cycles(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    pilot_id UUID NOT NULL REFERENCES pilots(id),
    predicted_position INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (cycle_id, user_id)
);

CREATE TABLE IF NOT EXISTS cycle_settlements (
    cycle_id UUID NOT NULL REFERENCES game_cycles(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    game1_penalty INTEGER NOT NULL,
    game1_score INTEGER NOT NULL,
    game2_score INTEGER NOT NULL,
    game3_score INTEGER NOT NULL,
    total_score INTEGER NOT NULL,
    calculated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (cycle_id, user_id)
);

ALTER TABLE user_scores
    ADD COLUMN IF NOT EXISTS cycle_id UUID REFERENCES game_cycles(id),
    ADD COLUMN IF NOT EXISTS source TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS uq_user_scores_cycle_source
    ON user_scores (cycle_id, user_id, source)
    WHERE cycle_id IS NOT NULL AND source IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_game_cycles_status ON game_cycles(status);
CREATE INDEX IF NOT EXISTS idx_game_cycles_close_at ON game_cycles(betting_close_at);
