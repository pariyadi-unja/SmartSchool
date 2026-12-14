package academic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Service struct {
	db           *pgxpool.Pool
	schoolConfig SchoolConfig
}

func NewService(db *pgxpool.Pool, schoolConfig SchoolConfig) *Service {
	return &Service{db: db, schoolConfig: schoolConfig}
}

type AcademicYear struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	StartsOn string    `json:"starts_on"`
	EndsOn   string    `json:"ends_on"`
	IsActive bool      `json:"is_active"`
	Created  time.Time `json:"created_at"`
}

type Semester struct {
	ID             string `json:"id"`
	AcademicYearID string `json:"academic_year_id"`
	Name           string `json:"name"`
	StartsOn       string `json:"starts_on"`
	EndsOn         string `json:"ends_on"`
	IsActive       bool   `json:"is_active"`
}

func (s *Service) CreateAcademicYear(ctx context.Context, tenantID, name, startsOn, endsOn string) (*AcademicYear, error) {
	if name == "" || startsOn == "" || endsOn == "" {
		return nil, fmt.Errorf("name, starts_on, and ends_on are required")
	}

	year := &AcademicYear{}
	err := s.db.QueryRow(ctx, `
        INSERT INTO academic_years (tenant_id, name, starts_on, ends_on)
        VALUES ($1::uuid, $2, $3::date, $4::date)
        RETURNING id::text, name, starts_on::text, ends_on::text, is_active, created_at`,
		tenantID, name, startsOn, endsOn).
		Scan(&year.ID, &year.Name, &year.StartsOn, &year.EndsOn, &year.IsActive, &year.Created)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("academic year %q already exists", name)
		}
		return nil, fmt.Errorf("create academic year: %w", err)
	}
	return year, nil
}

func (s *Service) ListAcademicYears(ctx context.Context, tenantID string) ([]AcademicYear, error) {
	rows, err := s.db.Query(ctx, `
        SELECT id::text, name, starts_on::text, ends_on::text, is_active, created_at
        FROM academic_years WHERE tenant_id = $1::uuid ORDER BY starts_on DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list academic years: %w", err)
	}
	defer rows.Close()

	years := []AcademicYear{}
	for rows.Next() {
		var year AcademicYear
		if err := rows.Scan(&year.ID, &year.Name, &year.StartsOn, &year.EndsOn, &year.IsActive, &year.Created); err != nil {
			return nil, fmt.Errorf("scan academic year: %w", err)
		}
		years = append(years, year)
	}
	return years, rows.Err()
}

func (s *Service) ActivateAcademicYear(ctx context.Context, tenantID, yearID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin activate year: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`UPDATE academic_years SET is_active = false, updated_at = now() WHERE tenant_id = $1::uuid AND is_active`,
		tenantID); err != nil {
		return fmt.Errorf("deactivate years: %w", err)
	}
	tag, err := tx.Exec(ctx,
		`UPDATE academic_years SET is_active = true, updated_at = now()
         WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, yearID)
	if err != nil {
		return fmt.Errorf("activate year: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func (s *Service) CreateSemester(ctx context.Context, tenantID, yearID, name, startsOn, endsOn string) (*Semester, error) {
	if name != "odd" && name != "even" {
		return nil, fmt.Errorf("semester name must be odd or even")
	}

	sem := &Semester{AcademicYearID: yearID}
	err := s.db.QueryRow(ctx, `
        INSERT INTO semesters (tenant_id, academic_year_id, name, starts_on, ends_on)
        VALUES ($1::uuid, $2::uuid, $3, $4::date, $5::date)
        RETURNING id::text, starts_on::text, ends_on::text, is_active`,
		tenantID, yearID, name, startsOn, endsOn).
		Scan(&sem.ID, &sem.StartsOn, &sem.EndsOn, &sem.IsActive)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("semester %s already exists for this year", name)
		}
		return nil, fmt.Errorf("create semester: %w", err)
	}
	sem.Name = name
	return sem, nil
}

func (s *Service) ActivateSemester(ctx context.Context, tenantID, semesterID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin activate semester: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`UPDATE semesters SET is_active = false, updated_at = now() WHERE tenant_id = $1::uuid AND is_active`,
		tenantID); err != nil {
		return fmt.Errorf("deactivate semesters: %w", err)
	}
	tag, err := tx.Exec(ctx,
		`UPDATE semesters SET is_active = true, updated_at = now()
         WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, semesterID)
	if err != nil {
		return fmt.Errorf("activate semester: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func (s *Service) ActiveSemester(ctx context.Context, tenantID string) (*Semester, error) {
	sem := &Semester{}
	err := s.db.QueryRow(ctx, `
        SELECT id::text, academic_year_id::text, name, starts_on::text, ends_on::text, is_active
        FROM semesters WHERE tenant_id = $1::uuid AND is_active LIMIT 1`, tenantID).
		Scan(&sem.ID, &sem.AcademicYearID, &sem.Name, &sem.StartsOn, &sem.EndsOn, &sem.IsActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no active semester; activate one first")
		}
		return nil, fmt.Errorf("load active semester: %w", err)
	}
	return sem, nil
}

type Subject struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

func (s *Service) CreateSubject(ctx context.Context, tenantID, code, name string) (*Subject, error) {
	if code == "" || name == "" {
		return nil, fmt.Errorf("code and name are required")
	}

	subject := &Subject{Code: code, Name: name}
	err := s.db.QueryRow(ctx, `
        INSERT INTO subjects (tenant_id, code, name)
        VALUES ($1::uuid, $2, $3)
        RETURNING id::text`,
		tenantID, code, name).Scan(&subject.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("subject code %q already exists", code)
		}
		return nil, fmt.Errorf("create subject: %w", err)
	}
	return subject, nil
}

func (s *Service) ListSubjects(ctx context.Context, tenantID string) ([]Subject, error) {
	rows, err := s.db.Query(ctx, `
        SELECT id::text, code, name FROM subjects
        WHERE tenant_id = $1::uuid AND deleted_at IS NULL ORDER BY code`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list subjects: %w", err)
	}
	defer rows.Close()

	subjects := []Subject{}
	for rows.Next() {
		var subject Subject
		if err := rows.Scan(&subject.ID, &subject.Code, &subject.Name); err != nil {
			return nil, fmt.Errorf("scan subject: %w", err)
		}
		subjects = append(subjects, subject)
	}
	return subjects, rows.Err()
}

type ClassGroup struct {
	ID              string `json:"id"`
	SemesterID      string `json:"semester_id"`
	Name            string `json:"name"`
	GradeLevel      int    `json:"grade_level"`
	HomeroomTeacher string `json:"homeroom_teacher_id"`
	StudentCount    int64  `json:"student_count"`
}

func (s *Service) CreateClassGroup(ctx context.Context, tenantID, semesterID, name string, gradeLevel int, homeroomTeacherID string) (*ClassGroup, error) {
	if semesterID == "" {
		active, err := s.ActiveSemester(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		semesterID = active.ID
	}
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if gradeLevel <= 0 {
		return nil, fmt.Errorf("grade_level must be positive")
	}

	group := &ClassGroup{SemesterID: semesterID, Name: name, GradeLevel: gradeLevel}
	err := s.db.QueryRow(ctx, `
        INSERT INTO class_groups (tenant_id, semester_id, name, grade_level, homeroom_teacher_id)
        VALUES ($1::uuid, $2::uuid, $3, $4, NULLIF($5, '')::uuid)
        RETURNING id::text`,
		tenantID, semesterID, name, gradeLevel, homeroomTeacherID).Scan(&group.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("class group %q already exists in this semester", name)
		}
		return nil, fmt.Errorf("create class group: %w", err)
	}
	return group, nil
}

func (s *Service) ListClassGroups(ctx context.Context, tenantID string) ([]ClassGroup, error) {
	rows, err := s.db.Query(ctx, `
        SELECT g.id::text, g.semester_id::text, g.name, g.grade_level,
               COALESCE(g.homeroom_teacher_id::text, ''),
               (SELECT count(*) FROM student_enrollments e
                WHERE e.tenant_id = g.tenant_id AND e.class_group_id = g.id)
        FROM class_groups g
        WHERE g.tenant_id = $1::uuid
        ORDER BY g.grade_level, g.name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list class groups: %w", err)
	}
	defer rows.Close()

	groups := []ClassGroup{}
	for rows.Next() {
		var group ClassGroup
		if err := rows.Scan(&group.ID, &group.SemesterID, &group.Name, &group.GradeLevel,
			&group.HomeroomTeacher, &group.StudentCount); err != nil {
			return nil, fmt.Errorf("scan class group: %w", err)
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

func (s *Service) EnrollStudent(ctx context.Context, tenantID, classGroupID, studentID string) error {
	tag, err := s.db.Exec(ctx, `
        INSERT INTO student_enrollments (tenant_id, student_id, class_group_id)
        SELECT $1::uuid, $2::uuid, $3::uuid
        WHERE EXISTS (
            SELECT 1 FROM class_groups g
            WHERE g.tenant_id = $1::uuid AND g.id = $3::uuid
        ) AND EXISTS (
            SELECT 1 FROM students st
            WHERE st.tenant_id = $1::uuid AND st.id = $2::uuid AND st.deleted_at IS NULL
        ) AND NOT EXISTS (
            SELECT 1 FROM student_enrollments e
            JOIN class_groups g2 ON g2.id = e.class_group_id AND g2.tenant_id = e.tenant_id
            WHERE e.tenant_id = $1::uuid
              AND e.student_id = $2::uuid
              AND g2.semester_id = (SELECT semester_id FROM class_groups WHERE tenant_id = $1::uuid AND id = $3::uuid)
        )`,
		tenantID, studentID, classGroupID)
	if err != nil {
		return fmt.Errorf("enroll student: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("student cannot be enrolled (not found or already enrolled in a class this semester)")
	}
	return nil
}

type TeachingAssignment struct {
	ID           string `json:"id"`
	SemesterID   string `json:"semester_id"`
	TeacherID    string `json:"teacher_id"`
	SubjectID    string `json:"subject_id"`
	ClassGroupID string `json:"class_group_id"`
	TeacherName  string `json:"teacher_name"`
	SubjectName  string `json:"subject_name"`
	ClassName    string `json:"class_name"`
}

func (s *Service) CreateTeachingAssignment(ctx context.Context, tenantID, semesterID, teacherID, subjectID, classGroupID string) (*TeachingAssignment, error) {
	if semesterID == "" {
		active, err := s.ActiveSemester(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		semesterID = active.ID
	}

	assignment := &TeachingAssignment{
		SemesterID:   semesterID,
		TeacherID:    teacherID,
		SubjectID:    subjectID,
		ClassGroupID: classGroupID,
	}
	err := s.db.QueryRow(ctx, `
        INSERT INTO teaching_assignments (tenant_id, semester_id, teacher_id, subject_id, class_group_id)
        VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid)
        RETURNING id::text`,
		tenantID, semesterID, teacherID, subjectID, classGroupID).Scan(&assignment.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("this teacher-subject-class assignment already exists")
		}
		return nil, fmt.Errorf("create teaching assignment: %w", err)
	}
	return assignment, nil
}

func (s *Service) ListTeachingAssignments(ctx context.Context, tenantID string) ([]TeachingAssignment, error) {
	rows, err := s.db.Query(ctx, `
        SELECT a.id::text, a.semester_id::text, a.teacher_id::text, a.subject_id::text,
               a.class_group_id::text, t.full_name, sb.name, g.name
        FROM teaching_assignments a
        JOIN teachers t ON t.id = a.teacher_id AND t.tenant_id = a.tenant_id
        JOIN subjects sb ON sb.id = a.subject_id AND sb.tenant_id = a.tenant_id
        JOIN class_groups g ON g.id = a.class_group_id AND g.tenant_id = a.tenant_id
        WHERE a.tenant_id = $1::uuid
        ORDER BY g.name, sb.name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list teaching assignments: %w", err)
	}
	defer rows.Close()

	assignments := []TeachingAssignment{}
	for rows.Next() {
		var assignment TeachingAssignment
		if err := rows.Scan(&assignment.ID, &assignment.SemesterID, &assignment.TeacherID,
			&assignment.SubjectID, &assignment.ClassGroupID, &assignment.TeacherName,
			&assignment.SubjectName, &assignment.ClassName); err != nil {
			return nil, fmt.Errorf("scan teaching assignment: %w", err)
		}
		assignments = append(assignments, assignment)
	}
	return assignments, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return false
}
