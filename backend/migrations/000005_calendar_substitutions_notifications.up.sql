ALTER TABLE school_profiles
    ADD COLUMN effective_days integer NOT NULL DEFAULT 31;
COMMENT ON COLUMN school_profiles.effective_days IS
    'Bitmask hari sekolah efektif: Senin=1, Selasa=2, Rabu=4, Kamis=8, Jumat=16, Sabtu=32, Minggu=64. Default 31 = Senin-Jumat.';

ALTER TABLE schedules
    ADD CONSTRAINT schedules_tenant_id_unique UNIQUE (tenant_id, id);

CREATE TABLE calendar_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    event_date date NOT NULL,
    kind text NOT NULL CHECK (kind IN ('holiday', 'activity')),
    description text NOT NULL,
    created_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, event_date, kind),
    FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX calendar_events_tenant_date_idx
    ON calendar_events (tenant_id, event_date);

CREATE TABLE schedule_substitutions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    schedule_id uuid NOT NULL,
    substitution_date date NOT NULL,
    substitute_teacher_id uuid NOT NULL,
    reason text,
    recorded_by_user_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, schedule_id, substitution_date),
    FOREIGN KEY (tenant_id, schedule_id) REFERENCES schedules (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, substitute_teacher_id) REFERENCES teachers (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, recorded_by_user_id) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX substitutions_tenant_date_idx
    ON schedule_substitutions (tenant_id, substitution_date);

CREATE TABLE notifications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    user_id uuid NOT NULL,
    student_id uuid,
    kind text NOT NULL CHECK (kind IN ('absence', 'info')),
    event_date date NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    read_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, user_id, student_id, kind, event_date),
    FOREIGN KEY (tenant_id, user_id) REFERENCES users (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX notifications_tenant_user_idx
    ON notifications (tenant_id, user_id, created_at DESC);
