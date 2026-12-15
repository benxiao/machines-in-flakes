-- Flights recorded by the ESP32 telemetry logger (~/fpv-logger), uploaded over
-- /api/v1/telemetry. The recordings (.etl) are files in FPV_TELEMETRY_DIR named
-- <flight_id>.etl; the rows here hold the logger's own summary.
CREATE TABLE telemetry_loggers (
    id           SERIAL PRIMARY KEY,
    name         TEXT        NOT NULL,
    token_sha256 BYTEA       NOT NULL UNIQUE,  -- the token itself is shown once, never stored
    device_id    TEXT        NOT NULL DEFAULT '',
    firmware     TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at TIMESTAMPTZ
);

CREATE TABLE telemetry_flights (
    flight_id   TEXT PRIMARY KEY,              -- <device>-<boot>-<n>, chosen by the logger
    logger_id   INTEGER REFERENCES telemetry_loggers(id) ON DELETE SET NULL,
    size_bytes  BIGINT      NOT NULL,
    crc32       TEXT        NOT NULL,          -- 8 lowercase hex digits
    start_utc   TIMESTAMPTZ,                   -- NULL: the logger had no clock
    duration_s  DOUBLE PRECISION,
    armed_s     DOUBLE PRECISION,
    metadata    JSONB       NOT NULL,          -- the create call's whole body
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    stored_at   TIMESTAMPTZ                    -- NULL: waiting for the recording
);
CREATE INDEX telemetry_flights_start ON telemetry_flights (start_utc);
