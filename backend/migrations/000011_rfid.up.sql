-- Perluas metode presensi: RFID (dan face untuk fase 3).
ALTER TABLE attendance_records DROP CONSTRAINT IF EXISTS attendance_records_method_check;
ALTER TABLE attendance_records
    ADD CONSTRAINT attendance_records_method_check
    CHECK (method IN ('gps_photo', 'manual_web', 'rfid', 'face'));

ALTER TABLE attendance_submissions DROP CONSTRAINT IF EXISTS attendance_submissions_method_check;
ALTER TABLE attendance_submissions
    ADD CONSTRAINT attendance_submissions_method_check
    CHECK (method IN ('gps_photo', 'manual_web', 'rfid', 'face'));

-- Perangkat pembaca RFID (ESP32 / gateway) per sekolah.
CREATE TABLE attendance_devices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    name text NOT NULL,
    location text,
    key_hash text NOT NULL UNIQUE,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    last_seen_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);

-- Pemetaan kartu RFID -> siswa atau guru.
CREATE TABLE rfid_cards (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    card_uid text NOT NULL,
    student_id uuid,
    teacher_id uuid,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, card_uid),
    CHECK (student_id IS NOT NULL OR teacher_id IS NOT NULL),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, teacher_id) REFERENCES teachers (tenant_id, id) ON DELETE CASCADE
);

-- Log setiap tap (termasuk yang ditolak) untuk audit & diagnosis.
CREATE TABLE rfid_taps (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    device_id uuid,
    card_uid text NOT NULL,
    student_id uuid,
    teacher_id uuid,
    result text NOT NULL,
    message text,
    tapped_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, device_id) REFERENCES attendance_devices (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX rfid_taps_tenant_time_idx
    ON rfid_taps (tenant_id, tapped_at DESC);
