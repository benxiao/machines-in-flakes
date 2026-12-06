-- Video metadata read with ffprobe: when it was recorded and how long it is.
-- probed marks rows already looked at (metadata may legitimately be missing).
ALTER TABLE session_videos
    ADD COLUMN recorded_at  TIMESTAMPTZ,
    ADD COLUMN duration_sec NUMERIC(8,1),
    ADD COLUMN probed       BOOLEAN NOT NULL DEFAULT FALSE;

-- Minutes flown in a session: the typed-in duration, else the total video length.
CREATE FUNCTION session_minutes(sid INTEGER) RETURNS INTEGER LANGUAGE sql STABLE AS $$
    SELECT COALESCE(
        NULLIF((SELECT duration_min FROM sessions WHERE id = sid), 0),
        (SELECT ROUND(SUM(duration_sec) / 60)::int FROM session_videos WHERE session_id = sid),
        0)
$$;
