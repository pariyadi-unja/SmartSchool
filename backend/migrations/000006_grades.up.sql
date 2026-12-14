CREATE TABLE grades (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    teaching_assignment_id uuid NOT NULL,
    student_id uuid NOT NULL,
    grade_type text NOT NULL CHECK (grade_type IN ('tugas', 'uh')),
    title text NOT NULL,
    score numeric(5, 2) NOT NULL CHECK (score >= 0 AND score <= 100),
    graded_by_user_id uuid,
    graded_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, teaching_assignment_id, student_id, grade_type, title),
    FOREIGN KEY (tenant_id, teaching_assignment_id) REFERENCES teaching_assignments (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, graded_by_user_id) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX grades_tenant_assignment_idx
    ON grades (tenant_id, teaching_assignment_id, grade_type, title);
