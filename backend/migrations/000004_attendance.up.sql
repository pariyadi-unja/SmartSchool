CREATE TABLE attendance_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    class_group_id uuid NOT NULL,
    session_date date NOT NULL,
    opened_by_user_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, class_group_id, session_date),
    FOREIGN KEY (tenant_id, class_group_id) REFERENCES class_groups (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, opened_by_user_id) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE attendance_submissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    client_submission_id text NOT NULL,
    user_id uuid NOT NULL,
    student_id uuid,
    session_id uuid,
    method text NOT NULL CHECK (method IN ('gps_photo', 'manual_web')),
    latitude double precision,
    longitude double precision,
    accuracy_m double precision,
    mock_location boolean NOT NULL DEFAULT false,
    distance_m double precision,
    photo_object_key text,
    photo_status text NOT NULL DEFAULT 'pending' CHECK (photo_status IN ('pending', 'uploaded', 'failed')),
    result text NOT NULL CHECK (result IN ('accepted', 'needs_review', 'rejected')),
    reject_reason text,
    local_date date NOT NULL,
    client_created_at timestamptz,
    server_received_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, client_submission_id),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, user_id) REFERENCES users (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE SET NULL,
    FOREIGN KEY (tenant_id, session_id) REFERENCES attendance_sessions (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX submissions_tenant_date_idx
    ON attendance_submissions (tenant_id, local_date);

CREATE INDEX submissions_needs_review_idx
    ON attendance_submissions (tenant_id, server_received_at DESC)
    WHERE result = 'needs_review';

CREATE TABLE attendance_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    session_id uuid NOT NULL,
    student_id uuid NOT NULL,
    status text NOT NULL CHECK (status IN ('present', 'permission', 'sick', 'absent')),
    method text NOT NULL CHECK (method IN ('gps_photo', 'manual_web')),
    recorded_by_user_id uuid,
    submission_id uuid,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, session_id, student_id),
    FOREIGN KEY (tenant_id, session_id) REFERENCES attendance_sessions (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, submission_id) REFERENCES attendance_submissions (tenant_id, id) ON DELETE SET NULL,
    FOREIGN KEY (tenant_id, recorded_by_user_id) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX records_tenant_student_idx
    ON attendance_records (tenant_id, student_id, recorded_at DESC);
