ALTER TABLE students ADD COLUMN IF NOT EXISTS nisn text;
ALTER TABLE teachers ADD COLUMN IF NOT EXISTS nuptk text;

CREATE UNIQUE INDEX IF NOT EXISTS students_tenant_nisn_unique
    ON students (tenant_id, nisn)
    WHERE nisn IS NOT NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS teachers_tenant_nuptk_unique
    ON teachers (tenant_id, nuptk)
    WHERE nuptk IS NOT NULL AND deleted_at IS NULL;
