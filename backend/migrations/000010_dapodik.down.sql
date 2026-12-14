DROP INDEX IF EXISTS teachers_tenant_nuptk_unique;
DROP INDEX IF EXISTS students_tenant_nisn_unique;
ALTER TABLE teachers DROP COLUMN IF EXISTS nuptk;
ALTER TABLE students DROP COLUMN IF EXISTS nisn;
