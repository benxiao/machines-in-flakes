-- 'shelved': not being flown but kept intact (unlike retired, keeps its parts).
ALTER TABLE drones DROP CONSTRAINT IF EXISTS drones_status_check;
ALTER TABLE drones ADD CONSTRAINT drones_status_check CHECK (status IN ('flying','build','retired','repairing','shelved'));
