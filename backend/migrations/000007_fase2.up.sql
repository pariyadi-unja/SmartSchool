-- ============ LMS ============

CREATE TABLE materials (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    teaching_assignment_id uuid NOT NULL,
    title text NOT NULL,
    description text,
    attachment_key text,
    published boolean NOT NULL DEFAULT true,
    created_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, teaching_assignment_id) REFERENCES teaching_assignments (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE assignments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    teaching_assignment_id uuid NOT NULL,
    title text NOT NULL,
    description text,
    due_date date,
    created_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, teaching_assignment_id) REFERENCES teaching_assignments (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE assignment_submissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    assignment_id uuid NOT NULL,
    student_id uuid NOT NULL,
    note text,
    attachment_key text,
    score numeric(5, 2) CHECK (score >= 0 AND score <= 100),
    feedback text,
    graded_by uuid,
    submitted_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, assignment_id, student_id),
    FOREIGN KEY (tenant_id, assignment_id) REFERENCES assignments (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, graded_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

-- ============ CBT ============

CREATE TABLE exams (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    teaching_assignment_id uuid NOT NULL,
    title text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    duration_minutes integer NOT NULL CHECK (duration_minutes > 0),
    shuffle boolean NOT NULL DEFAULT false,
    published boolean NOT NULL DEFAULT false,
    created_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, teaching_assignment_id) REFERENCES teaching_assignments (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE exam_questions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    exam_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('multiple_choice', 'essay')),
    question text NOT NULL,
    options jsonb NOT NULL DEFAULT '[]'::jsonb,
    answer_key text,
    points numeric(5, 2) NOT NULL DEFAULT 1 CHECK (points > 0),
    order_no integer NOT NULL DEFAULT 1,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, exam_id) REFERENCES exams (tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE exam_participants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    exam_id uuid NOT NULL,
    student_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'assigned' CHECK (status IN ('assigned', 'started', 'submitted', 'graded')),
    started_at timestamptz,
    finished_at timestamptz,
    answers jsonb NOT NULL DEFAULT '{}'::jsonb,
    mcq_score numeric(5, 2) NOT NULL DEFAULT 0,
    essay_score numeric(5, 2),
    final_score numeric(5, 2),
    UNIQUE (tenant_id, exam_id, student_id),
    FOREIGN KEY (tenant_id, exam_id) REFERENCES exams (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE RESTRICT
);

-- ============ PPDB ============

CREATE TABLE ppdb_registrants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    registration_number text NOT NULL,
    full_name text NOT NULL,
    nisn text,
    birth_date date,
    gender text CHECK (gender IN ('L', 'P')),
    previous_school text,
    parent_name text NOT NULL,
    phone text NOT NULL,
    address text,
    target_grade integer NOT NULL DEFAULT 7,
    status text NOT NULL DEFAULT 'baru' CHECK (status IN ('baru', 'diverifikasi', 'lulus', 'tidak_lulus', 'daftar_ulang')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, registration_number),
    UNIQUE (tenant_id, nisn)
);

-- ============ Keuangan ============

CREATE TABLE invoices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    student_id uuid NOT NULL,
    title text NOT NULL,
    amount numeric(12, 2) NOT NULL CHECK (amount > 0),
    due_date date,
    status text NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid', 'paid', 'cancel')),
    created_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, student_id, title),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    invoice_id uuid NOT NULL,
    amount numeric(12, 2) NOT NULL CHECK (amount > 0),
    method text NOT NULL DEFAULT 'tunai' CHECK (method IN ('tunai', 'transfer', 'qris', 'gateway')),
    reference text,
    paid_at timestamptz NOT NULL DEFAULT now(),
    recorded_by uuid,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES invoices (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, recorded_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

-- ============ BK ============

CREATE TABLE counseling_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    student_id uuid NOT NULL,
    counselor_user_id uuid NOT NULL,
    session_date date NOT NULL,
    category text NOT NULL DEFAULT 'pribadi' CHECK (category IN ('pribadi', 'sosial', 'belajar', 'karier')),
    summary text NOT NULL,
    follow_up text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, counselor_user_id) REFERENCES users (tenant_id, id) ON DELETE RESTRICT
);

CREATE TABLE point_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    student_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('pelanggaran', 'penghargaan')),
    category text NOT NULL,
    points integer NOT NULL,
    description text,
    event_date date NOT NULL,
    recorded_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, recorded_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);
