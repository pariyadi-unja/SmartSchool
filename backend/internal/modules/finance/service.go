package finance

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
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

type Invoice struct {
	ID            string   `json:"id"`
	StudentID     string   `json:"student_id"`
	NIS           string   `json:"nis"`
	FullName      string   `json:"full_name"`
	Title         string   `json:"title"`
	Amount        float64  `json:"amount"`
	PaidTotal     float64  `json:"paid_total"`
	DueDate       *string  `json:"due_date"`
	Status        string   `json:"status"`
}

type CreateInvoiceInput struct {
	StudentIDs []string
	ClassGroupID string
	Title      string
	Amount     float64
	DueDate    string
	UserID     string
}

// CreateInvoices issues one invoice per student, either for an explicit list
// or for every student enrolled in a class group.
func (s *Service) CreateInvoices(ctx context.Context, tenantID string, input CreateInvoiceInput) (int, error) {
	if input.Title == "" {
		return 0, fmt.Errorf("title is required")
	}
	if input.Amount <= 0 {
		return 0, fmt.Errorf("amount must be positive")
	}

	var count int
	err := s.db.QueryRow(ctx, `
        WITH targets AS (
            SELECT e.student_id
            FROM student_enrollments e
            WHERE e.tenant_id = $1::uuid
              AND (
                ($2::uuid IS NOT NULL AND e.class_group_id = $2::uuid)
                OR ($3::uuid[] IS NOT NULL AND e.student_id = ANY($3::uuid[]))
              )
        ),
        inserted AS (
            INSERT INTO invoices (tenant_id, student_id, title, amount, due_date, created_by)
            SELECT $1::uuid, t.student_id, $4, $5, NULLIF($6, '')::date, NULLIF($7, '')::uuid
            FROM targets t
            WHERE NOT EXISTS (
                SELECT 1 FROM invoices i
                WHERE i.tenant_id = $1::uuid AND i.student_id = t.student_id AND i.title = $4 AND i.status <> 'cancel'
            )
            RETURNING id
        )
        SELECT count(*) FROM inserted`,
		tenantID, input.ClassGroupID, input.StudentIDs, input.Title, input.Amount, input.DueDate, input.UserID).
		Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("create invoices: %w", err)
	}
	return count, nil
}

func (s *Service) ListInvoices(ctx context.Context, tenantID, studentID, status string, limit, offset int) ([]Invoice, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	condition := ""
	args := []any{tenantID, limit, offset}
	if studentID != "" {
		condition += " AND i.student_id = $4::uuid"
		args = append(args, studentID)
	}
	if status != "" {
		args = append(args, status)
		condition += fmt.Sprintf(" AND i.status = $%d", len(args))
	}

	rows, err := s.db.Query(ctx, `
        SELECT i.id::text, i.student_id::text, st.nis, st.full_name, i.title,
               i.amount::float8, COALESCE((SELECT sum(p.amount)::float8 FROM payments p
                    WHERE p.tenant_id = i.tenant_id AND p.invoice_id = i.id), 0),
               i.due_date::text, i.status
        FROM invoices i
        JOIN students st ON st.id = i.student_id AND st.tenant_id = i.tenant_id
        WHERE i.tenant_id = $1::uuid`+condition+`
        ORDER BY i.created_at DESC
        LIMIT $2 OFFSET $3`, args...)
	if err != nil {
		return nil, fmt.Errorf("list invoices: %w", err)
	}
	defer rows.Close()

	items := []Invoice{}
	for rows.Next() {
		var invoice Invoice
		if err := rows.Scan(&invoice.ID, &invoice.StudentID, &invoice.NIS, &invoice.FullName,
			&invoice.Title, &invoice.Amount, &invoice.PaidTotal, &invoice.DueDate, &invoice.Status); err != nil {
			return nil, fmt.Errorf("scan invoice: %w", err)
		}
		items = append(items, invoice)
	}
	return items, rows.Err()
}

type Payment struct {
	ID        string  `json:"id"`
	InvoiceID string  `json:"invoice_id"`
	Amount    float64 `json:"amount"`
	Method    string  `json:"method"`
	Reference *string `json:"reference"`
	PaidAt    string  `json:"paid_at"`
}

type RecordPaymentInput struct {
	InvoiceID string
	Amount    float64
	Method    string
	Reference string
	UserID    string
}

var validMethods = map[string]bool{"tunai": true, "transfer": true, "qris": true, "gateway": true}

// RecordPayment adds a payment to an invoice; the invoice flips to paid when
// cumulative payments cover the amount. Partial payments are allowed.
func (s *Service) RecordPayment(ctx context.Context, tenantID string, input RecordPaymentInput) (*Payment, error) {
	if input.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	if !validMethods[input.Method] {
		return nil, fmt.Errorf("method must be tunai, transfer, qris, or gateway")
	}

	var invoiceStatus string
	var invoiceAmount float64
	err := s.db.QueryRow(ctx, `
        SELECT status, amount::float8 FROM invoices
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, input.InvoiceID).Scan(&invoiceStatus, &invoiceAmount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load invoice: %w", err)
	}
	if invoiceStatus == "cancel" {
		return nil, fmt.Errorf("invoice is cancelled")
	}

	var paidTotal float64
	err = s.db.QueryRow(ctx, `
        SELECT COALESCE(sum(amount), 0)::float8 FROM payments
        WHERE tenant_id = $1::uuid AND invoice_id = $2::uuid`,
		tenantID, input.InvoiceID).Scan(&paidTotal)
	if err != nil {
		return nil, fmt.Errorf("sum payments: %w", err)
	}

	payment := &Payment{
		InvoiceID: input.InvoiceID, Amount: input.Amount, Method: input.Method,
		PaidAt: time.Now().Format("2006-01-02 15:04"),
	}
	err = s.db.QueryRow(ctx, `
        INSERT INTO payments (tenant_id, invoice_id, amount, method, reference, recorded_by)
        VALUES ($1::uuid, $2::uuid, $3, $4, NULLIF($5, ''), NULLIF($6, '')::uuid)
        RETURNING id::text, to_char(paid_at, 'YYYY-MM-DD HH24:MI')`,
		tenantID, input.InvoiceID, input.Amount, input.Method, input.Reference, input.UserID).
		Scan(&payment.ID, &payment.PaidAt)
	if err != nil {
		return nil, fmt.Errorf("record payment: %w", err)
	}
	if input.Reference != "" {
		payment.Reference = &input.Reference
	}

	if paidTotal+input.Amount >= invoiceAmount {
		if _, err := s.db.Exec(ctx, `
            UPDATE invoices SET status = 'paid', updated_at = now()
            WHERE tenant_id = $1::uuid AND id = $2::uuid`,
			tenantID, input.InvoiceID); err != nil {
			return nil, fmt.Errorf("mark invoice paid: %w", err)
		}
	}
	return payment, nil
}

func (s *Service) ListPayments(ctx context.Context, tenantID, invoiceID string) ([]Payment, error) {
	rows, err := s.db.Query(ctx, `
        SELECT p.id::text, p.invoice_id::text, p.amount::float8, p.method, p.reference, to_char(p.paid_at, 'YYYY-MM-DD HH24:MI')
        FROM payments p
        WHERE p.tenant_id = $1::uuid AND p.invoice_id = $2::uuid
        ORDER BY p.paid_at DESC`,
		tenantID, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	items := []Payment{}
	for rows.Next() {
		var payment Payment
		var reference *string
		if err := rows.Scan(&payment.ID, &payment.InvoiceID, &payment.Amount,
			&payment.Method, &reference, &payment.PaidAt); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		payment.Reference = reference
		items = append(items, payment)
	}
	return items, rows.Err()
}

// StudentInvoicesAndPayments is the wali/bendahara summary for one student.
func (s *Service) StudentSummary(ctx context.Context, tenantID, studentID string) (unpaidTotal, paidTotal float64, unpaidCount int, err error) {
	err = s.db.QueryRow(ctx, `
        SELECT
            COALESCE(sum(amount) FILTER (WHERE status = 'unpaid'), 0)::float8,
            COALESCE(sum(amount) FILTER (WHERE status = 'paid'), 0)::float8,
            count(*) FILTER (WHERE status = 'unpaid')
        FROM invoices WHERE tenant_id = $1::uuid AND student_id = $2::uuid`,
		tenantID, studentID).Scan(&unpaidTotal, &paidTotal, &unpaidCount)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("student summary: %w", err)
	}
	return unpaidTotal, paidTotal, unpaidCount, nil
}
