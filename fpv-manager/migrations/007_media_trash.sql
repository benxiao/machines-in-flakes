-- Deleting a drone, session, part or battery removed its photo and video rows
-- (triggers and ON DELETE CASCADE) but left the files in FPV_VIDEO_DIR forever.
-- Every deleted media row now queues its filename here, in the same transaction
-- as the delete, so a rolled-back delete queues nothing. The app removes each
-- queued file once no row references it any more (mediatrash.go).
CREATE TABLE media_trash (
    filename  TEXT PRIMARY KEY,
    queued_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE FUNCTION queue_media_file() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO media_trash (filename) VALUES (OLD.filename) ON CONFLICT DO NOTHING;
    RETURN OLD;
END $$;

CREATE TRIGGER photos_queue_file AFTER DELETE ON photos
    FOR EACH ROW EXECUTE FUNCTION queue_media_file();
CREATE TRIGGER session_videos_queue_file AFTER DELETE ON session_videos
    FOR EACH ROW EXECUTE FUNCTION queue_media_file();
