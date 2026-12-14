package cbt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// StudentIDForUser resolves the student linked to a login account.
func (s *Service) StudentIDForUser(ctx context.Context, tenantID, userID string) (string, error) {
	var studentID string
	err := s.db.QueryRow(ctx,
		`SELECT id::text FROM students WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND deleted_at IS NULL LIMIT 1`,
		tenantID, userID).Scan(&studentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("no student linked to this account")
		}
		return "", fmt.Errorf("resolve student: %w", err)
	}
	return studentID, nil
}

// ---------- Exam management ----------

type Exam struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	DurationMin int    `json:"duration_minutes"`
	Published   bool   `json:"published"`
	QuestionCnt int64  `json:"question_count"`
}

type CreateExamInput struct {
	Title           string
	StartsAt        string
	EndsAt          string
	DurationMinutes int
}

func (s *Service) CreateExam(ctx context.Context, tenantID, assignmentID, userID string, input CreateExamInput) (*Exam, error) {
	if input.Title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if input.DurationMinutes <= 0 {
		return nil, fmt.Errorf("duration_minutes must be positive")
	}

	exam := &Exam{
		Title:       input.Title,
		StartsAt:    input.StartsAt,
		EndsAt:      input.EndsAt,
		DurationMin: input.DurationMinutes,
	}
	err := s.db.QueryRow(ctx, `
        INSERT INTO exams (tenant_id, teaching_assignment_id, title, starts_at, ends_at, duration_minutes, created_by)
        SELECT $1::uuid, $2::uuid, $3, $4::timestamptz, $5::timestamptz, $6, NULLIF($7, '')::uuid
        WHERE EXISTS (SELECT 1 FROM teaching_assignments a
                      WHERE a.tenant_id = $1::uuid AND a.id = $2::uuid)
        RETURNING id::text`,
		tenantID, assignmentID, input.Title, input.StartsAt, input.EndsAt, input.DurationMinutes, userID).
		Scan(&exam.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("teaching assignment not found")
		}
		return nil, fmt.Errorf("create exam: %w", err)
	}

	// Assign every enrolled student of the class as a participant.
	if _, err := s.db.Exec(ctx, `
        INSERT INTO exam_participants (tenant_id, exam_id, student_id)
        SELECT $1::uuid, $2::uuid, e.student_id
        FROM exams x
        JOIN teaching_assignments a ON a.tenant_id = x.tenant_id
             AND a.id = x.teaching_assignment_id
        JOIN student_enrollments e ON e.tenant_id = x.tenant_id
             AND e.class_group_id = a.class_group_id
        WHERE x.tenant_id = $1::uuid AND x.id = $2::uuid
        ON CONFLICT (tenant_id, exam_id, student_id) DO NOTHING`,
		tenantID, exam.ID); err != nil {
		return nil, fmt.Errorf("assign participants: %w", err)
	}
	return exam, nil
}

func (s *Service) ListExams(ctx context.Context, tenantID, assignmentID string) ([]Exam, error) {
	rows, err := s.db.Query(ctx, `
        SELECT e.id::text, e.title, to_char(e.starts_at, 'YYYY-MM-DD HH24:MI'),
               to_char(e.ends_at, 'YYYY-MM-DD HH24:MI'), e.duration_minutes, e.published,
               (SELECT count(*) FROM exam_questions q WHERE q.tenant_id = e.tenant_id AND q.exam_id = e.id)
        FROM exams e
        WHERE e.tenant_id = $1::uuid AND e.teaching_assignment_id = $2::uuid
        ORDER BY e.starts_at DESC`,
		tenantID, assignmentID)
	if err != nil {
		return nil, fmt.Errorf("list exams: %w", err)
	}
	defer rows.Close()

	exams := []Exam{}
	for rows.Next() {
		var exam Exam
		if err := rows.Scan(&exam.ID, &exam.Title, &exam.StartsAt, &exam.EndsAt,
			&exam.DurationMin, &exam.Published, &exam.QuestionCnt); err != nil {
			return nil, fmt.Errorf("scan exam: %w", err)
		}
		exams = append(exams, exam)
	}
	return exams, rows.Err()
}

func (s *Service) PublishExam(ctx context.Context, tenantID, examID string, published bool) error {
	tag, err := s.db.Exec(ctx,
		`UPDATE exams SET published = $3, updated_at = now()
         WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, examID, published)
	if err != nil {
		return fmt.Errorf("publish exam: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------- Questions ----------

type Question struct {
	ID       string   `json:"id"`
	Kind     string   `json:"kind"`
	Question string   `json:"question"`
	Options  []string `json:"options"`
	Points   float64  `json:"points"`
	OrderNo  int      `json:"order_no"`
	AnswerKey string  `json:"answer_key,omitempty"` // hidden on student endpoints
}

type AddQuestionInput struct {
	Kind      string   `json:"kind"`
	Question  string   `json:"question"`
	Options   []string `json:"options"`
	AnswerKey string   `json:"answer_key"`
	Points    float64  `json:"points"`
}

func (s *Service) AddQuestion(ctx context.Context, tenantID, examID string, input AddQuestionInput) (*Question, error) {
	if input.Question == "" {
		return nil, fmt.Errorf("question is required")
	}
	if input.Kind != "multiple_choice" && input.Kind != "essay" {
		return nil, fmt.Errorf("kind must be multiple_choice or essay")
	}
	if input.Kind == "multiple_choice" && input.AnswerKey == "" {
		return nil, fmt.Errorf("answer_key is required for multiple_choice")
	}
	if input.Points <= 0 {
		input.Points = 1
	}

	optionsJSON, err := json.Marshal(input.Options)
	if err != nil {
		return nil, fmt.Errorf("marshal options: %w", err)
	}

	question := &Question{
		Kind: input.Kind, Question: input.Question, Options: input.Options,
		Points: input.Points, AnswerKey: input.AnswerKey,
	}
	err = s.db.QueryRow(ctx, `
        INSERT INTO exam_questions (tenant_id, exam_id, kind, question, options, answer_key, points, order_no)
        SELECT $1::uuid, $2::uuid, $3, $4, $5::jsonb, NULLIF($6, ''), $7,
               COALESCE((SELECT max(order_no) + 1 FROM exam_questions
                         WHERE tenant_id = $1::uuid AND exam_id = $2::uuid), 1)
        WHERE EXISTS (SELECT 1 FROM exams e WHERE e.tenant_id = $1::uuid AND e.id = $2::uuid)
        RETURNING id::text, order_no`,
		tenantID, examID, input.Kind, input.Question, string(optionsJSON), input.AnswerKey, input.Points).
		Scan(&question.ID, &question.OrderNo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("exam not found")
		}
		return nil, fmt.Errorf("add question: %w", err)
	}
	return question, nil
}

func (s *Service) DeleteQuestion(ctx context.Context, tenantID, questionID string) error {
	tag, err := s.db.Exec(ctx,
		`DELETE FROM exam_questions WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, questionID)
	if err != nil {
		return fmt.Errorf("delete question: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) listQuestions(ctx context.Context, tenantID, examID string, includeAnswers bool) ([]Question, error) {
	answerKey := "COALESCE(q.answer_key, '')"
	if !includeAnswers {
		answerKey = "''"
	}
	rows, err := s.db.Query(ctx, fmt.Sprintf(`
        SELECT q.id::text, q.kind, q.question, to_jsonb(q.options), q.points::float8, q.order_no, %s
        FROM exam_questions q
        WHERE q.tenant_id = $1::uuid AND q.exam_id = $2::uuid
        ORDER BY q.order_no`, answerKey), tenantID, examID)
	if err != nil {
		return nil, fmt.Errorf("list questions: %w", err)
	}
	defer rows.Close()

	questions := []Question{}
	for rows.Next() {
		var question Question
		var optionsJSON []byte
		if err := rows.Scan(&question.ID, &question.Kind, &question.Question,
			&optionsJSON, &question.Points, &question.OrderNo, &question.AnswerKey); err != nil {
			return nil, fmt.Errorf("scan question: %w", err)
		}
		if err := json.Unmarshal(optionsJSON, &question.Options); err != nil {
			question.Options = []string{}
		}
		questions = append(questions, question)
	}
	return questions, rows.Err()
}

// ---------- Student exam flow ----------

type ParticipantExam struct {
	ExamID    string `json:"exam_id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	StartsAt  string `json:"starts_at"`
	EndsAt    string `json:"ends_at"`
	Duration  int    `json:"duration_minutes"`
	Deadline  string `json:"deadline"`
	FinalScore *float64 `json:"final_score"`
}

func (s *Service) MyExams(ctx context.Context, tenantID, studentID string) ([]ParticipantExam, error) {
	rows, err := s.db.Query(ctx, `
        SELECT e.id::text, e.title, p.status,
               to_char(e.starts_at, 'YYYY-MM-DD HH24:MI'), to_char(e.ends_at, 'YYYY-MM-DD HH24:MI'),
               e.duration_minutes,
               COALESCE(to_char(e.starts_at + (e.duration_minutes || ' minutes')::interval, 'YYYY-MM-DD HH24:MI'), ''),
               COALESCE(p.final_score::text, '') AS final
        FROM exam_participants p
        JOIN exams e ON e.id = p.exam_id AND e.tenant_id = p.tenant_id
        WHERE p.tenant_id = $1::uuid AND p.student_id = $2::uuid AND e.published
        ORDER BY e.starts_at`,
		tenantID, studentID)
	if err != nil {
		return nil, fmt.Errorf("my exams: %w", err)
	}
	defer rows.Close()

	exams := []ParticipantExam{}
	for rows.Next() {
		var exam ParticipantExam
		var finalScore string
		if err := rows.Scan(&exam.ExamID, &exam.Title, &exam.Status, &exam.StartsAt,
			&exam.EndsAt, &exam.Duration, &exam.Deadline, &finalScore); err != nil {
			return nil, fmt.Errorf("scan exam: %w", err)
		}
		if finalScore != "" {
			var score float64
			if _, err := fmt.Sscanf(finalScore, "%f", &score); err == nil {
				exam.FinalScore = &score
			}
		}
		exams = append(exams, exam)
	}
	return exams, rows.Err()
}

// StartExam opens a participant's session (server-side timer starts here).
func (s *Service) StartExam(ctx context.Context, tenantID, examID, studentID string) (*ParticipantExam, []Question, error) {
	var status string
	var startsAt, endsAt time.Time
	var durationMinutes int
	var published bool
	err := s.db.QueryRow(ctx, `
        SELECT e.published, e.starts_at, e.ends_at, e.duration_minutes, p.status
        FROM exam_participants p
        JOIN exams e ON e.id = p.exam_id AND e.tenant_id = p.tenant_id
        WHERE p.tenant_id = $1::uuid AND p.exam_id = $2::uuid AND p.student_id = $3::uuid`,
		tenantID, examID, studentID).Scan(&published, &startsAt, &endsAt, &durationMinutes, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, fmt.Errorf("exam not assigned to you")
		}
		return nil, nil, fmt.Errorf("load exam: %w", err)
	}

	now := time.Now()
	switch {
	case !published:
		return nil, nil, fmt.Errorf("exam is not published")
	case status == "submitted" || status == "graded":
		return nil, nil, fmt.Errorf("exam already submitted")
	case now.Before(startsAt):
		return nil, nil, fmt.Errorf("exam has not started yet")
	case now.After(endsAt):
		return nil, nil, fmt.Errorf("exam window has closed")
	}

	if status != "started" {
		if _, err := s.db.Exec(ctx, `
            UPDATE exam_participants SET status = 'started', started_at = now()
            WHERE tenant_id = $1::uuid AND exam_id = $2::uuid AND student_id = $3::uuid`,
			tenantID, examID, studentID); err != nil {
			return nil, nil, fmt.Errorf("start exam: %w", err)
		}
	}

	deadline := now.Add(time.Duration(durationMinutes) * time.Minute)
	if deadline.After(endsAt) {
		deadline = endsAt
	}

	questions, err := s.listQuestions(ctx, tenantID, examID, false)
	if err != nil {
		return nil, nil, err
	}

	exam := &ParticipantExam{
		ExamID: examID, Status: "started", Duration: durationMinutes,
		Deadline: deadline.Format("2006-01-02 15:04"),
	}
	return exam, questions, nil
}

// SubmitExam grades multiple-choice answers server-side and stores everything.
func (s *Service) SubmitExam(ctx context.Context, tenantID, examID, studentID string, rawAnswers []byte) (*ParticipantExam, error) {
	var status string
	var startedNull *time.Time
	var startedAt time.Time
	err := s.db.QueryRow(ctx, `
        SELECT p.status, p.started_at
        FROM exam_participants p
        JOIN exams e ON e.id = p.exam_id AND e.tenant_id = p.tenant_id
        WHERE p.tenant_id = $1::uuid AND p.exam_id = $2::uuid AND p.student_id = $3::uuid`,
		tenantID, examID, studentID).Scan(&status, &startedNull)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("exam not assigned to you")
		}
		return nil, fmt.Errorf("load participant: %w", err)
	}
	if status == "submitted" || status == "graded" {
		return nil, fmt.Errorf("exam already submitted")
	}
	if startedNull == nil {
		return nil, fmt.Errorf("exam has not been started")
	}
	startedAt = *startedNull

	var endsAt time.Time
	var durationMinutes int
	err = s.db.QueryRow(ctx,
		`SELECT ends_at, duration_minutes FROM exams WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, examID).Scan(&endsAt, &durationMinutes)
	if err != nil {
		return nil, fmt.Errorf("load exam: %w", err)
	}
	now := time.Now()
	if now.After(startedAt.Add(time.Duration(durationMinutes) * time.Minute)) && now.After(endsAt.Add(-time.Second)) {
		// Past both personal deadline and window: reject late submissions.
		if now.After(endsAt) {
			return nil, fmt.Errorf("exam window has closed")
		}
		return nil, fmt.Errorf("exam time is over")
	}

	answers := map[string]string{}
	if err := json.Unmarshal(rawAnswers, &answers); err != nil {
		return nil, fmt.Errorf("invalid answers payload")
	}

	// Server-side MCQ auto-grading.
	rows, err := s.db.Query(ctx, `
        SELECT id::text, kind, COALESCE(answer_key, ''), points::float8
        FROM exam_questions
        WHERE tenant_id = $1::uuid AND exam_id = $2::uuid`,
		tenantID, examID)
	if err != nil {
		return nil, fmt.Errorf("load questions: %w", err)
	}
	defer rows.Close()

	var mcqScore float64
	var essayPoints, answeredMCQ float64
	for rows.Next() {
		var questionID, kind, answerKey string
		var points float64
		if err := rows.Scan(&questionID, &kind, &answerKey, &points); err != nil {
			return nil, fmt.Errorf("scan question: %w", err)
		}
		if kind != "multiple_choice" {
			essayPoints += points
			continue
		}
		if answerKey != "" {
			answeredMCQ += points
		}
		if given, ok := answers[questionID]; ok && answerKey != "" &&
			equalsFold(given, answerKey) {
			mcqScore += points
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate questions: %w", err)
	}
	_ = answeredMCQ

	answersJSON, err := json.Marshal(answers)
	if err != nil {
		return nil, fmt.Errorf("marshal answers: %w", err)
	}

	tag, err := s.db.Exec(ctx, `
        UPDATE exam_participants SET status = 'submitted', finished_at = now(),
               answers = $4::jsonb, mcq_score = $5
        WHERE tenant_id = $1::uuid AND exam_id = $2::uuid AND student_id = $3::uuid
          AND status IN ('assigned', 'started')`,
		tenantID, examID, studentID, string(answersJSON), mcqScore)
	if err != nil {
		return nil, fmt.Errorf("submit exam: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("exam already submitted")
	}

	exam := &ParticipantExam{ExamID: examID, Status: "submitted", Duration: durationMinutes}
	return exam, nil
}

func equalsFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'a' && ca <= 'z' {
			ca -= 32
		}
		if cb >= 'a' && cb <= 'z' {
			cb -= 32
		}
		if ca != cb {
			return false
		}
	}
	return true
}

// GradeEssays sets per-question essay scores; final = mcq + essay total.
func (s *Service) GradeEssays(ctx context.Context, tenantID, examID, participantID string, essayScores map[string]float64) (*ParticipantExam, error) {
	var mcqScore float64
	err := s.db.QueryRow(ctx, `
        SELECT mcq_score::float8 FROM exam_participants
        WHERE tenant_id = $1::uuid AND exam_id = $2::uuid AND id = $3::uuid`,
		tenantID, examID, participantID).Scan(&mcqScore)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load participant: %w", err)
	}

	rows, err := s.db.Query(ctx, `
        SELECT q.id::text, q.kind, q.points::float8
        FROM exam_questions q
        WHERE q.tenant_id = $1::uuid AND q.exam_id = $2::uuid`,
		tenantID, examID)
	if err != nil {
		return nil, fmt.Errorf("load questions: %w", err)
	}
	defer rows.Close()

	var essayTotal float64
	for rows.Next() {
		var questionID, kind string
		var points float64
		if err := rows.Scan(&questionID, &kind, &points); err != nil {
			return nil, fmt.Errorf("scan question: %w", err)
		}
		if kind == "essay" {
			if score, ok := essayScores[questionID]; ok {
				if score < 0 || score > points {
					return nil, fmt.Errorf("essay score for %s must be 0..%.2f", questionID, points)
				}
				essayTotal += score
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate questions: %w", err)
	}

	final := mcqScore + essayTotal
	var finalOut *float64
	if essayTotal > 0 || mcqScore > 0 {
		finalOut = &final
	}

	if _, err := s.db.Exec(ctx, `
        UPDATE exam_participants SET status = 'graded', essay_score = $4, final_score = $5
        WHERE tenant_id = $1::uuid AND exam_id = $2::uuid AND id = $3::uuid`,
		tenantID, examID, participantID, essayTotal, finalOut); err != nil {
		return nil, fmt.Errorf("grade essays: %w", err)
	}

	exam := &ParticipantExam{ExamID: examID, Status: "graded", FinalScore: finalOut}
	return exam, nil
}

// ExamParticipants lists participants with scores for a given exam.
func (s *Service) ExamParticipants(ctx context.Context, tenantID, examID string) ([]map[string]any, error) {
	rows, err := s.db.Query(ctx, `
        SELECT p.id::text, st.nis, st.full_name, p.status,
               COALESCE(p.mcq_score::text, ''), COALESCE(p.essay_score::text, ''),
               COALESCE(p.final_score::text, '')
        FROM exam_participants p
        JOIN students st ON st.id = p.student_id AND st.tenant_id = p.tenant_id
        WHERE p.tenant_id = $1::uuid AND p.exam_id = $2::uuid
        ORDER BY st.full_name`,
		tenantID, examID)
	if err != nil {
		return nil, fmt.Errorf("list participants: %w", err)
	}
	defer rows.Close()

	items := []map[string]any{}
	for rows.Next() {
		var id, nis, fullName, status, mcq, essay, final string
		if err := rows.Scan(&id, &nis, &fullName, &status, &mcq, &essay, &final); err != nil {
			return nil, fmt.Errorf("scan participant: %w", err)
		}
		items = append(items, map[string]any{
			"id": id, "nis": nis, "full_name": fullName, "status": status,
			"mcq_score": mcq, "essay_score": essay, "final_score": final,
		})
	}
	return items, rows.Err()
}
