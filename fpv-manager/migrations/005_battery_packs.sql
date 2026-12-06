-- Individual battery packs. Each battery model row now has one pack per unit
-- owned, labelled A, B, C… batteries.count stays the number of active packs
-- (kept in step by a trigger), so existing code and the MCP server still work.

CREATE TABLE battery_packs (
    id               SERIAL PRIMARY KEY,
    battery_id       INTEGER NOT NULL REFERENCES batteries(id) ON DELETE CASCADE,
    label            TEXT NOT NULL,
    state            TEXT NOT NULL DEFAULT 'storage' CHECK (state IN ('storage','charged','empty')),
    state_changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    history_cycles   INTEGER NOT NULL DEFAULT 0, -- cycles before per-pack logging (estimated)
    retired_at       TIMESTAMPTZ,
    notes            TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (battery_id, label)
);
CREATE INDEX idx_battery_packs_battery ON battery_packs(battery_id);

-- Which packs flew in a session (and on which drone).
CREATE TABLE session_packs (
    session_id INTEGER NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    pack_id    INTEGER NOT NULL REFERENCES battery_packs(id) ON DELETE CASCADE,
    drone_id   INTEGER REFERENCES drones(id) ON DELETE SET NULL,
    uses       INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (session_id, pack_id)
);
CREATE INDEX idx_session_packs_pack ON session_packs(pack_id);

-- Internal-resistance readings (average per cell, milliohms).
CREATE TABLE pack_readings (
    id          SERIAL PRIMARY KEY,
    pack_id     INTEGER NOT NULL REFERENCES battery_packs(id) ON DELETE CASCADE,
    measured_on DATE NOT NULL DEFAULT CURRENT_DATE,
    ir_mohm     NUMERIC(6,2) NOT NULL,
    notes       TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_pack_readings_pack ON pack_readings(pack_id, measured_on);

-- Next unused label for a model: A..Z, then 27, 28, …
CREATE FUNCTION next_pack_label(bid INTEGER) RETURNS TEXT LANGUAGE sql STABLE AS $$
    SELECT l FROM (
        SELECT CASE WHEN g <= 26 THEN chr(64 + g) ELSE g::text END AS l, g
        FROM generate_series(1, 1000) g
    ) c
    WHERE NOT EXISTS (SELECT 1 FROM battery_packs p WHERE p.battery_id = bid AND p.label = c.l)
    ORDER BY g LIMIT 1
$$;

-- Keep active packs = batteries.count: add packs, or retire the newest ones.
CREATE FUNCTION sync_battery_packs() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    active INTEGER;
BEGIN
    SELECT COUNT(*) INTO active FROM battery_packs WHERE battery_id = NEW.id AND retired_at IS NULL;
    WHILE active < NEW.count LOOP
        INSERT INTO battery_packs (battery_id, label) VALUES (NEW.id, next_pack_label(NEW.id));
        active := active + 1;
    END LOOP;
    IF active > NEW.count THEN
        UPDATE battery_packs SET retired_at = NOW()
        WHERE id IN (SELECT id FROM battery_packs WHERE battery_id = NEW.id AND retired_at IS NULL
                     ORDER BY created_at DESC, id DESC LIMIT active - NEW.count);
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER batteries_sync_packs AFTER INSERT OR UPDATE OF count ON batteries
    FOR EACH ROW EXECUTE FUNCTION sync_battery_packs();

-- Create packs for existing models (fires the trigger once per row)…
UPDATE batteries SET count = count;

-- …and spread each model's past pack uses evenly over its packs as history.
UPDATE battery_packs p SET history_cycles = h.share
FROM (
    SELECT bp.id,
           u.total / n.cnt + CASE WHEN row_number() OVER (PARTITION BY bp.battery_id ORDER BY bp.label) <= u.total % n.cnt THEN 1 ELSE 0 END AS share
    FROM battery_packs bp
    JOIN (SELECT battery_id, COUNT(*)::int AS cnt FROM battery_packs GROUP BY battery_id) n ON n.battery_id = bp.battery_id
    JOIN (SELECT battery_id, COALESCE(SUM(count),0)::int AS total FROM session_drone_batteries GROUP BY battery_id) u ON u.battery_id = bp.battery_id
) h
WHERE h.id = p.id;
