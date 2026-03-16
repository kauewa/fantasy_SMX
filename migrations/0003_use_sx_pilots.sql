-- Migration 0003: Migrate game tables from pilots (UUID) to sx_pilots (BIGINT)
--
-- Drop tables referencing pilots, recreate with BIGINT pilot_id → sx_pilots.
-- Also updates race_results.pilot_id to BIGINT.
-- Drops the pilots table entirely (pilots now managed by scrapers via sx_pilots).

-- ─── Drop dependent tables (safe in dev — assumed empty) ────────────────────
DROP TABLE IF EXISTS game3_predictions;
DROP TABLE IF EXISTS game2_predictions;
DROP TABLE IF EXISTS game1_predictions;
DROP TABLE IF EXISTS game_cycle_featured_pilots;
DROP TABLE IF EXISTS race_results;
DROP TABLE IF EXISTS pilots;

-- ─── Recreate with BIGINT pilot_id ──────────────────────────────────────────
CREATE TABLE IF NOT EXISTS game_cycle_featured_pilots (
    cycle_id    UUID    NOT NULL REFERENCES game_cycles(id) ON DELETE CASCADE,
    slot        INTEGER NOT NULL,
    pilot_id    BIGINT  NOT NULL REFERENCES sx_pilots(id),
    PRIMARY KEY (cycle_id, slot),
    UNIQUE (cycle_id, pilot_id)
);

CREATE TABLE IF NOT EXISTS game1_predictions (
    cycle_id            UUID    NOT NULL REFERENCES game_cycles(id) ON DELETE CASCADE,
    user_id             UUID    NOT NULL REFERENCES users(id),
    pilot_id            BIGINT  NOT NULL REFERENCES sx_pilots(id),
    predicted_position  INTEGER NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (cycle_id, user_id, pilot_id)
);

CREATE TABLE IF NOT EXISTS game2_predictions (
    cycle_id            UUID    NOT NULL REFERENCES game_cycles(id) ON DELETE CASCADE,
    user_id             UUID    NOT NULL REFERENCES users(id),
    category            TEXT    NOT NULL,
    predicted_position  INTEGER NOT NULL,
    pilot_id            BIGINT  NOT NULL REFERENCES sx_pilots(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (cycle_id, user_id, category, predicted_position),
    UNIQUE (cycle_id, user_id, category, pilot_id)
);

CREATE TABLE IF NOT EXISTS game3_predictions (
    cycle_id            UUID    NOT NULL REFERENCES game_cycles(id) ON DELETE CASCADE,
    user_id             UUID    NOT NULL REFERENCES users(id),
    pilot_id            BIGINT  NOT NULL REFERENCES sx_pilots(id),
    predicted_position  INTEGER NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (cycle_id, user_id)
);

CREATE TABLE IF NOT EXISTS race_results (
    id              UUID    PRIMARY KEY,
    championship    TEXT    NOT NULL,
    stage_name      TEXT    NOT NULL,
    pilot_id        BIGINT  NOT NULL REFERENCES sx_pilots(id),
    position        INTEGER NOT NULL,
    points          INTEGER NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_game1_predictions_cycle ON game1_predictions(cycle_id);
CREATE INDEX IF NOT EXISTS idx_game2_predictions_cycle ON game2_predictions(cycle_id);
CREATE INDEX IF NOT EXISTS idx_game3_predictions_cycle ON game3_predictions(cycle_id);
CREATE INDEX IF NOT EXISTS idx_race_results_pilot      ON race_results(pilot_id);
