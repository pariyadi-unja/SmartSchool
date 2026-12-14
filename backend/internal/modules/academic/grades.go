package academic

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Grade struct {
	ID         string   `json:"id"`
	StudentID  string   `json:"student_id"`
	NIS        string   `json:"nis"`
	FullName   string   `json:"full_name"`
	GradeType  string   `json:"grade_type"`
	Title      string   `json:"title"`
	Score      float64  `json:"score"`
}

type GradeEntryInput struct {
	StudentID string  `json:"student_id"`
	Score     float64 `json:"score"`
}

type SetGradesInput struct {
	Title     string           `json:"title"`
	GradeType string           `json:"grade_type"`
	Scores    []GradeEntryInput `json:"scores"`
}

type StudentAttendanceProvider interface {
	// SemesterAttendanceCounts returns per-status record counts for one student
	// within a semester's date range.
	SemesterAttendanceCounts(ctx context.Context, tenantID, semesterID, studentID string) (present, permission, sick, absent int, err error)
}

type ReportStudent struct {
	ID        string    `json:"id"`
	NIS       string    `json:"nis"`
	FullName  string    `json:"full_name"`
	Gender    *string   `json:"gender"`
	BirthDate *string   `json:"birth_date"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type GradeService struct {
	db     *pgxpool.Pool
	attend StudentAttendanceProvider
}

func NewGradeService(db *pgxpool.Pool, attend StudentAttendanceProvider) *GradeService {
	return &GradeService{db: db, attend: attend}
}

var validGradeTypes = map[string]bool{"tugas": true, "uh": true}

// SetGrades upserts one column of scores (a titled tugas/uh) for a class.
func (s *GradeService) SetGrades(ctx context.Context, tenantID, assignmentID, userID string, input SetGradesInput) (int, error) {
	if input.Title == "" {
		return 0, fmt.Errorf("title is required")
	}
	if !validGradeTypes[input.GradeType] {
		return 0, fmt.Errorf("grade_type must be tugas or uh")
	}
	if len(input.Scores) == 0 {
		return 0, fmt.Errorf("scores are required")
	}

	set := 0
	for _, entry := range input.Scores {
		if entry.Score < 0 || entry.Score > 100 {
			return set, fmt.Errorf("scores must be between 0 and 100")
		}
		tag, err := s.db.Exec(ctx, `
            INSERT INTO grades (tenant_id, teaching_assignment_id, student_id, grade_type, title, score, graded_by_user_id)
            SELECT $1::uuid, $2::uuid, $3::uuid, $4, $5, $6, NULLIF($7, '')::uuid
            FROM teaching_assignments a
            WHERE a.tenant_id = $1::uuid AND a.id = $2::uuid
              AND EXISTS (
                  SELECT 1 FROM student_enrollments e
                  WHERE e.tenant_id = $1::uuid
                    AND e.student_id = $3::uuid
                    AND e.class_group_id = a.class_group_id
              )
            ON CONFLICT (tenant_id, teaching_assignment_id, student_id, grade_type, title) DO UPDATE SET
                score = EXCLUDED.score,
                graded_by_user_id = EXCLUDED.graded_by_user_id,
                updated_at = now()`,
			tenantID, assignmentID, entry.StudentID, input.GradeType, input.Title, entry.Score, userID)
		if err != nil {
			return set, fmt.Errorf("save grade: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return set, fmt.Errorf("student is not enrolled in this class")
		}
		set++
	}
	return set, nil
}

type GradeList struct {
	Items  []Grade  `json:"items"`
	Titles  []string `json:"titles"`
}

func (s *GradeService) ListGrades(ctx context.Context, tenantID, assignmentID string) (*GradeList, error) {
	rows, err := s.db.Query(ctx, `
        SELECT g.id::text, g.student_id::text, st.nis, st.full_name,
               g.grade_type, g.title, g.score::float8
        FROM grades g
        JOIN students st ON st.id = g.student_id AND st.tenant_id = g.tenant_id
        WHERE g.tenant_id = $1::uuid AND g.teaching_assignment_id = $2::uuid
        ORDER BY st.full_name, g.grade_type, g.title`,
		tenantID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("list grades: %w", err)
	}
	defer rows.Close()

	list := &GradeList{Items: []Grade{}, Titles: []string{}}
	seen := map[string]bool{}
	for rows.Next() {
		var grade Grade
		if err := rows.Scan(&grade.ID, &grade.StudentID, &grade.NIS, &grade.FullName,
			&grade.GradeType, &grade.Title, &grade.Score); err != nil {
			return nil, fmt.Errorf("scan grade: %w", err)
		}
		key := grade.GradeType + ":" + grade.Title
		if !seen[key] {
			seen[key] = true
			list.Titles = append(list.Titles, grade.Title)
		}
		list.Items = append(list.Items, grade)
	}
	return list, rows.Err()
}

func (s *GradeService) DeleteGrade(ctx context.Context, tenantID, gradeID string) error {
	tag, err := s.db.Exec(ctx,
		`DELETE FROM grades WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, gradeID)
	if err != nil {
		return fmt.Errorf("delete grade: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type ReportRow struct {
	SubjectID   string   `json:"subject_id"`
	SubjectName string   `json:"subject_name"`
	TeacherName string   `json:"teacher_name"`
	AvgTugas    *float64 `json:"avg_tugas"`
	AvgUH       *float64 `json:"avg_uh"`
	Final       *float64 `json:"final"`
	EntryCount  int      `json:"entry_count"`
}

type ReportCard struct {
	Student   ReportStudent `json:"student"`
	Semester  Semester      `json:"semester"`
	Rows      []ReportRow   `json:"rows"`
	Attendance struct {
		Present    int `json:"present"`
		Permission int `json:"permission"`
		Sick       int `json:"sick"`
		Absent     int `json:"absent"`
	} `json:"attendance"`
}

// ReportCard assembles the semester e-rapor for one student: per-subject
// averages (final = 40% tugas + 60% UH when both exist) plus attendance counts.
func (s *GradeService) ReportCard(ctx context.Context, tenantID, semesterID, studentID string) (*ReportCard, error) {
	student, err := s.studentInfo(ctx, tenantID, studentID)
	if err != nil {
		return nil, err
	}
	semester, err := s.semesterInfo(ctx, tenantID, semesterID)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, `
        SELECT sb.id::text, sb.name, t.full_name,
               avg(g.score) FILTER (WHERE g.grade_type = 'tugas')::float8,
               avg(g.score) FILTER (WHERE g.grade_type = 'uh')::float8,
               count(g.id)
        FROM teaching_assignments a
        JOIN subjects sb ON sb.id = a.subject_id AND sb.tenant_id = a.tenant_id
        JOIN teachers t ON t.id = a.teacher_id AND t.tenant_id = a.tenant_id
        LEFT JOIN grades g ON g.tenant_id = a.tenant_id
            AND g.teaching_assignment_id = a.id
            AND g.student_id = $3::uuid
        WHERE a.tenant_id = $1::uuid AND a.semester_id = $2::uuid
        GROUP BY sb.id, sb.name, t.full_name
        ORDER BY sb.name`,
		tenantID, semesterID, studentID)
	if err != nil {
		return nil, fmt.Errorf("load report rows: %w", err)
	}
	defer rows.Close()

	report := &ReportCard{Student: *student, Semester: *semester, Rows: []ReportRow{}}
	for rows.Next() {
		var row ReportRow
		if err := rows.Scan(&row.SubjectID, &row.SubjectName, &row.TeacherName,
			&row.AvgTugas, &row.AvgUH, &row.EntryCount); err != nil {
			return nil, fmt.Errorf("scan report row: %w", err)
		}
		row.Final = finalScore(row.AvgTugas, row.AvgUH)
		report.Rows = append(report.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate report rows: %w", err)
	}

	present, permission, sick, absent, err := s.attend.SemesterAttendanceCounts(ctx, tenantID, semesterID, studentID)
	if err != nil {
		return nil, fmt.Errorf("load attendance summary: %w", err)
	}
	report.Attendance.Present = present
	report.Attendance.Permission = permission
	report.Attendance.Sick = sick
	report.Attendance.Absent = absent

	return report, nil
}

func finalScore(avgTugas, avgUH *float64) *float64 {
	switch {
	case avgTugas != nil && avgUH != nil:
		v := *avgTugas*0.4 + *avgUH*0.6
		return &v
	case avgTugas != nil:
		return avgTugas
	case avgUH != nil:
		return avgUH
	default:
		return nil
	}
}

func (s *GradeService) studentInfo(ctx context.Context, tenantID, studentID string) (*ReportStudent, error) {
	var student ReportStudent
	err := s.db.QueryRow(ctx, `
        SELECT id::text, nis, full_name, gender, birth_date::text, status, created_at
        FROM students
        WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL`,
		tenantID, studentID).
		Scan(&student.ID, &student.NIS, &student.FullName, &student.Gender,
			&student.BirthDate, &student.Status, &student.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("student not found")
	}
	return &student, nil
}

func (s *GradeService) semesterInfo(ctx context.Context, tenantID, semesterID string) (*Semester, error) {
	var semester Semester
	err := s.db.QueryRow(ctx, `
        SELECT id::text, academic_year_id::text, name, starts_on::text, ends_on::text, is_active
        FROM semesters
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, semesterID).
		Scan(&semester.ID, &semester.AcademicYearID, &semester.Name, &semester.StartsOn,
			&semester.EndsOn, &semester.IsActive)
	if err != nil {
		return nil, fmt.Errorf("semester not found")
	}
	return &semester, nil
}
