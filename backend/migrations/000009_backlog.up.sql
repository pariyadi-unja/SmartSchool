-- ============ Perizinan (izin/sakit digital) ============
CREATE TABLE leave_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    student_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('izin', 'sakit')),
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    reason text,
    attachment_key text,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    requested_by uuid,
    decided_by uuid,
    decided_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_on >= starts_on),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, requested_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL,
    FOREIGN KEY (tenant_id, decided_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX leave_requests_tenant_student_idx
    ON leave_requests (tenant_id, student_id, starts_on DESC);

-- ============ Ekstrakurikuler ============
CREATE TABLE extracurriculars (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    name text NOT NULL,
    coach_teacher_id uuid,
    schedule_note text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, name),
    FOREIGN KEY (tenant_id, coach_teacher_id) REFERENCES teachers (tenant_id, id) ON DELETE SET NULL
);

CREATE TABLE extracurricular_members (
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    extracurricular_id uuid NOT NULL,
    student_id uuid NOT NULL,
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, extracurricular_id, student_id),
    FOREIGN KEY (tenant_id, extracurricular_id) REFERENCES extracurriculars (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE extracurricular_attendance (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    extracurricular_id uuid NOT NULL,
    student_id uuid NOT NULL,
    meeting_date date NOT NULL,
    status text NOT NULL CHECK (status IN ('present', 'absent', 'permission')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, extracurricular_id, student_id, meeting_date),
    FOREIGN KEY (tenant_id, extracurricular_id) REFERENCES extracurriculars (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE CASCADE
);

-- ============ PPDB: kuota & seleksi ============
CREATE TABLE ppdb_quotas (
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    target_grade integer NOT NULL CHECK (target_grade BETWEEN 1 AND 12),
    quota integer NOT NULL CHECK (quota >= 0),
    PRIMARY KEY (tenant_id, target_grade)
);

-- ============ RPP & Jurnal Guru ============
CREATE TABLE teaching_documents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    teaching_assignment_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('rpp', 'jurnal')),
    title text NOT NULL,
    doc_date date,
    content text,
    attachment_key text,
    created_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, teaching_assignment_id) REFERENCES teaching_assignments (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX teaching_documents_tenant_assignment_idx
    ON teaching_documents (tenant_id, teaching_assignment_id, kind, doc_date DESC);

-- ============ Operasional: Buku Tamu ============
CREATE TABLE visitor_logs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    full_name text NOT NULL,
    institution text,
    purpose text NOT NULL,
    phone text,
    host_name text,
    check_in timestamptz NOT NULL DEFAULT now(),
    check_out timestamptz,
    recorded_by uuid,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, recorded_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX visitor_logs_tenant_checkin_idx
    ON visitor_logs (tenant_id, check_in DESC);

-- ============ Operasional: Perpustakaan ============
CREATE TABLE books (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    title text NOT NULL,
    author text,
    isbn text,
    copies integer NOT NULL DEFAULT 1 CHECK (copies >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);

CREATE TABLE book_loans (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    book_id uuid NOT NULL,
    student_id uuid NOT NULL,
    borrowed_at date NOT NULL DEFAULT current_date,
    due_date date,
    returned_at date,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, book_id) REFERENCES books (tenant_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id) ON DELETE RESTRICT
);

CREATE INDEX book_loans_tenant_student_idx
    ON book_loans (tenant_id, student_id, borrowed_at DESC);

-- ============ Operasional: Kasir Kantin ============
CREATE TABLE canteen_products (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    name text NOT NULL,
    price numeric(10, 2) NOT NULL CHECK (price > 0),
    stock integer NOT NULL DEFAULT 0 CHECK (stock >= 0),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);

CREATE TABLE canteen_sales (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    buyer_student_id uuid,
    total numeric(10, 2) NOT NULL CHECK (total > 0),
    paid_with text NOT NULL DEFAULT 'cash' CHECK (paid_with IN ('cash', 'card')),
    items jsonb NOT NULL DEFAULT '[]'::jsonb,
    recorded_by uuid,
    sold_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, buyer_student_id) REFERENCES students (tenant_id, id) ON DELETE SET NULL,
    FOREIGN KEY (tenant_id, recorded_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX canteen_sales_tenant_sold_idx
    ON canteen_sales (tenant_id, sold_at DESC);

-- ============ Operasional: Surat & Arsip ============
CREATE TABLE letters (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants(id) ON DELETE RESTRICT,
    direction text NOT NULL CHECK (direction IN ('in', 'out')),
    number text NOT NULL,
    letter_date date NOT NULL,
    subject text NOT NULL,
    correspondent text,
    summary text,
    attachment_key text,
    created_by uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX letters_tenant_date_idx
    ON letters (tenant_id, letter_date DESC);
