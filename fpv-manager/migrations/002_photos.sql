-- One photos table for every owner type, replacing the 11 per-type *_photos
-- tables (identical columns). Photo ids are renumbered; files on disk are untouched.

CREATE TABLE photos (
    id            SERIAL PRIMARY KEY,
    owner_type    TEXT NOT NULL CHECK (owner_type IN ('drone', 'frame', 'fc', 'esc', 'motor', 'vtx', 'gps', 'rx', 'battery', 'prop', 'session')),
    owner_id      INTEGER NOT NULL,
    filename      TEXT NOT NULL,
    original_name TEXT NOT NULL DEFAULT '',
    notes         TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_photos_owner ON photos(owner_type, owner_id, created_at);

INSERT INTO photos (owner_type, owner_id, filename, original_name, notes, created_at)
SELECT * FROM (
    SELECT 'drone', drone_id, filename, original_name, notes, created_at FROM drone_photos
    UNION ALL SELECT 'frame', frame_id, filename, original_name, notes, created_at FROM frame_photos
    UNION ALL SELECT 'fc', fc_id, filename, original_name, notes, created_at FROM fc_photos
    UNION ALL SELECT 'esc', esc_id, filename, original_name, notes, created_at FROM esc_photos
    UNION ALL SELECT 'motor', motor_id, filename, original_name, notes, created_at FROM motor_photos
    UNION ALL SELECT 'vtx', vtx_id, filename, original_name, notes, created_at FROM vtx_photos
    UNION ALL SELECT 'gps', gps_id, filename, original_name, notes, created_at FROM gps_photos
    UNION ALL SELECT 'rx', rx_id, filename, original_name, notes, created_at FROM rx_photos
    UNION ALL SELECT 'battery', battery_id, filename, original_name, notes, created_at FROM battery_photos
    UNION ALL SELECT 'prop', prop_id, filename, original_name, notes, created_at FROM prop_photos
    UNION ALL SELECT 'session', session_id, filename, original_name, notes, created_at FROM session_photos
) old ORDER BY created_at;

DROP TABLE drone_photos, frame_photos, fc_photos, esc_photos, motor_photos, vtx_photos, gps_photos, rx_photos, battery_photos, prop_photos, session_photos;

-- Replaces the old ON DELETE CASCADE: deleting an owner deletes its photo rows.
CREATE FUNCTION delete_owner_photos() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM photos WHERE owner_type = TG_ARGV[0] AND owner_id = OLD.id;
    RETURN OLD;
END $$;
CREATE TRIGGER drones_photos_cleanup AFTER DELETE ON drones FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('drone');
CREATE TRIGGER frames_photos_cleanup AFTER DELETE ON frames FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('frame');
CREATE TRIGGER flight_controllers_photos_cleanup AFTER DELETE ON flight_controllers FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('fc');
CREATE TRIGGER escs_photos_cleanup AFTER DELETE ON escs FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('esc');
CREATE TRIGGER motors_photos_cleanup AFTER DELETE ON motors FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('motor');
CREATE TRIGGER vtx_units_photos_cleanup AFTER DELETE ON vtx_units FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('vtx');
CREATE TRIGGER gps_modules_photos_cleanup AFTER DELETE ON gps_modules FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('gps');
CREATE TRIGGER radio_receivers_photos_cleanup AFTER DELETE ON radio_receivers FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('rx');
CREATE TRIGGER batteries_photos_cleanup AFTER DELETE ON batteries FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('battery');
CREATE TRIGGER propellers_photos_cleanup AFTER DELETE ON propellers FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('prop');
CREATE TRIGGER sessions_photos_cleanup AFTER DELETE ON sessions FOR EACH ROW EXECUTE FUNCTION delete_owner_photos('session');
