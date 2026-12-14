DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS schedule_substitutions;
DROP TABLE IF EXISTS calendar_events;
ALTER TABLE schedules DROP CONSTRAINT IF EXISTS schedules_tenant_id_unique;
ALTER TABLE school_profiles DROP COLUMN IF EXISTS effective_days;
