DROP TABLE IF EXISTS rfid_taps;
DROP TABLE IF EXISTS rfid_cards;
DROP TABLE IF EXISTS attendance_devices;

ALTER TABLE attendance_submissions DROP CONSTRAINT IF EXISTS attendance_submissions_method_check;
ALTER TABLE attendance_submissions
    ADD CONSTRAINT attendance_submissions_method_check
    CHECK (method IN ('gps_photo', 'manual_web'));

ALTER TABLE attendance_records DROP CONSTRAINT IF EXISTS attendance_records_method_check;
ALTER TABLE attendance_records
    ADD CONSTRAINT attendance_records_method_check
    CHECK (method IN ('gps_photo', 'manual_web'));
