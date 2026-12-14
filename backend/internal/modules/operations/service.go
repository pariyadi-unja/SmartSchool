package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

func jsonMarshal(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("marshal json: %w", err)
	}
	return string(raw), nil
}

func jsonUnmarshal(raw []byte, target any) error {
	return json.Unmarshal(raw, target)
}

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// ---------- Buku Tamu ----------

type Visitor struct {
	ID        string  `json:"id"`
	FullName  string  `json:"full_name"`
	Institution *string `json:"institution"`
	Purpose   string  `json:"purpose"`
	Phone     *string `json:"phone"`
	HostName  *string `json:"host_name"`
	CheckIn   string  `json:"check_in"`
	CheckOut  *string `json:"check_out"`
}

func (s *Service) CheckInVisitor(ctx context.Context, tenantID, fullName, institution, purpose, phone, hostName, userID string) (*Visitor, error) {
	if fullName == "" || purpose == "" {
		return nil, fmt.Errorf("full_name dan purpose wajib diisi")
	}
	visitor := &Visitor{FullName: fullName, Purpose: purpose}
	err := s.db.QueryRow(ctx, `
        INSERT INTO visitor_logs (tenant_id, full_name, institution, purpose, phone, host_name, recorded_by)
        VALUES ($1::uuid, $2, NULLIF($3, ''), $4, NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, '')::uuid)
        RETURNING id::text, to_char(check_in, 'YYYY-MM-DD HH24:MI')`,
		tenantID, fullName, institution, purpose, phone, hostName, userID).
		Scan(&visitor.ID, &visitor.CheckIn)
	if err != nil {
		return nil, fmt.Errorf("check in visitor: %w", err)
	}
	return visitor, nil
}

func (s *Service) CheckOutVisitor(ctx context.Context, tenantID, visitorID string) error {
	tag, err := s.db.Exec(ctx, `
        UPDATE visitor_logs SET check_out = now()
        WHERE tenant_id = $1::uuid AND id = $2::uuid AND check_out IS NULL`,
		tenantID, visitorID)
	if err != nil {
		return fmt.Errorf("check out visitor: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListVisitors(ctx context.Context, tenantID, date string) ([]Visitor, error) {
	condition := ""
	args := []any{tenantID}
	if date != "" {
		condition = " AND check_in::date = $2::date"
		args = append(args, date)
	}
	rows, err := s.db.Query(ctx, `
        SELECT id::text, full_name, institution, purpose, phone, host_name,
               to_char(check_in, 'YYYY-MM-DD HH24:MI'), to_char(check_out, 'YYYY-MM-DD HH24:MI')
        FROM visitor_logs
        WHERE tenant_id = $1::uuid`+condition+`
        ORDER BY check_in DESC LIMIT 200`, args...)
	if err != nil {
		return nil, fmt.Errorf("list visitors: %w", err)
	}
	defer rows.Close()

	items := []Visitor{}
	for rows.Next() {
		var visitor Visitor
		if err := rows.Scan(&visitor.ID, &visitor.FullName, &visitor.Institution, &visitor.Purpose,
			&visitor.Phone, &visitor.HostName, &visitor.CheckIn, &visitor.CheckOut); err != nil {
			return nil, fmt.Errorf("scan visitor: %w", err)
		}
		items = append(items, visitor)
	}
	return items, rows.Err()
}

// ---------- Perpustakaan ----------

type Book struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Author *string `json:"author"`
	ISBN   *string `json:"isbn"`
	Copies int     `json:"copies"`
	OnLoan int     `json:"on_loan"`
}

func (s *Service) AddBook(ctx context.Context, tenantID, title, author, isbn string, copies int) (*Book, error) {
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if copies <= 0 {
		copies = 1
	}
	book := &Book{Title: title, Copies: copies}
	err := s.db.QueryRow(ctx, `
        INSERT INTO books (tenant_id, title, author, isbn, copies)
        VALUES ($1::uuid, $2, NULLIF($3, ''), NULLIF($4, ''), $5)
        RETURNING id::text`,
		tenantID, title, author, isbn, copies).Scan(&book.ID)
	if err != nil {
		return nil, fmt.Errorf("add book: %w", err)
	}
	if author != "" {
		book.Author = &author
	}
	if isbn != "" {
		book.ISBN = &isbn
	}
	return book, nil
}

func (s *Service) ListBooks(ctx context.Context, tenantID string) ([]Book, error) {
	rows, err := s.db.Query(ctx, `
        SELECT b.id::text, b.title, b.author, b.isbn, b.copies,
               (SELECT count(*) FROM book_loans l
                WHERE l.tenant_id = b.tenant_id AND l.book_id = b.id AND l.returned_at IS NULL)
        FROM books b
        WHERE b.tenant_id = $1::uuid
        ORDER BY b.title`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list books: %w", err)
	}
	defer rows.Close()

	items := []Book{}
	for rows.Next() {
		var book Book
		if err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Copies, &book.OnLoan); err != nil {
			return nil, fmt.Errorf("scan book: %w", err)
		}
		items = append(items, book)
	}
	return items, rows.Err()
}

type Loan struct {
	ID         string `json:"id"`
	BookID     string `json:"book_id"`
	BookTitle  string `json:"book_title"`
	StudentID  string `json:"student_id"`
	NIS        string `json:"nis"`
	FullName   string `json:"full_name"`
	BorrowedAt string `json:"borrowed_at"`
	DueDate    *string `json:"due_date"`
	ReturnedAt *string `json:"returned_at"`
}

func (s *Service) BorrowBook(ctx context.Context, tenantID, bookID, studentID, dueDate string) (*Loan, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
        UPDATE books SET copies = copies - 1, updated_at = now()
        WHERE tenant_id = $1::uuid AND id = $2::uuid AND copies > 0`,
		tenantID, bookID)
	if err != nil {
		return nil, fmt.Errorf("reserve copy: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("stok buku habis atau buku tidak ditemukan")
	}

	loan := &Loan{BookID: bookID, StudentID: studentID}
	var dueStr string
	err = tx.QueryRow(ctx, `
        INSERT INTO book_loans (tenant_id, book_id, student_id, due_date)
        SELECT $1::uuid, $2::uuid, $3::uuid, NULLIF($4, '')::date
        WHERE EXISTS (SELECT 1 FROM students st
                      WHERE st.tenant_id = $1::uuid AND st.id = $3::uuid AND st.deleted_at IS NULL)
        RETURNING id::text, borrowed_at::text, COALESCE(due_date::text, '')`,
		tenantID, bookID, studentID, dueDate).
		Scan(&loan.ID, &loan.BorrowedAt, &dueStr)
	if err != nil {
		return nil, fmt.Errorf("siswa tidak ditemukan")
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if dueDate != "" {
		loan.DueDate = &dueDate
	}
	return loan, nil
}

func (s *Service) ReturnBook(ctx context.Context, tenantID, loanID string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var bookID string
	err = tx.QueryRow(ctx, `
        UPDATE book_loans SET returned_at = current_date
        WHERE tenant_id = $1::uuid AND id = $2::uuid AND returned_at IS NULL
        RETURNING book_id::text`,
		tenantID, loanID).Scan(&bookID)
	if err != nil {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx, `
        UPDATE books SET copies = copies + 1, updated_at = now()
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, bookID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) ListLoans(ctx context.Context, tenantID, studentID string, activeOnly bool) ([]Loan, error) {
	condition := ""
	args := []any{tenantID}
	if studentID != "" {
		condition += fmt.Sprintf(" AND l.student_id = $%d::uuid", len(args)+1)
		args = append(args, studentID)
	}
	if activeOnly {
		condition += " AND l.returned_at IS NULL"
	}
	rows, err := s.db.Query(ctx, `
        SELECT l.id::text, l.book_id::text, b.title, l.student_id::text, st.nis, st.full_name,
               l.borrowed_at::text, l.due_date::text, l.returned_at::text
        FROM book_loans l
        JOIN books b ON b.id = l.book_id AND b.tenant_id = l.tenant_id
        JOIN students st ON st.id = l.student_id AND st.tenant_id = l.tenant_id
        WHERE l.tenant_id = $1::uuid`+condition+`
        ORDER BY l.borrowed_at DESC LIMIT 200`, args...)
	if err != nil {
		return nil, fmt.Errorf("list loans: %w", err)
	}
	defer rows.Close()

	items := []Loan{}
	for rows.Next() {
		var loan Loan
		if err := rows.Scan(&loan.ID, &loan.BookID, &loan.BookTitle, &loan.StudentID,
			&loan.NIS, &loan.FullName, &loan.BorrowedAt, &loan.DueDate, &loan.ReturnedAt); err != nil {
			return nil, fmt.Errorf("scan loan: %w", err)
		}
		items = append(items, loan)
	}
	return items, rows.Err()
}

// ---------- Kantin ----------

type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
	Active bool   `json:"active"`
}

func (s *Service) AddProduct(ctx context.Context, tenantID, name string, price float64, stock int) (*Product, error) {
	if name == "" || price <= 0 {
		return nil, fmt.Errorf("name dan price > 0 diperlukan")
	}
	if stock < 0 {
		stock = 0
	}
	product := &Product{Name: name, Price: price, Stock: stock, Active: true}
	err := s.db.QueryRow(ctx, `
        INSERT INTO canteen_products (tenant_id, name, price, stock)
        VALUES ($1::uuid, $2, $3, $4)
        RETURNING id::text`,
		tenantID, name, price, stock).Scan(&product.ID)
	if err != nil {
		return nil, fmt.Errorf("add product: %w", err)
	}
	return product, nil
}

func (s *Service) ListProducts(ctx context.Context, tenantID string) ([]Product, error) {
	rows, err := s.db.Query(ctx, `
        SELECT id::text, name, price::float8, stock, active
        FROM canteen_products WHERE tenant_id = $1::uuid
        ORDER BY name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	items := []Product{}
	for rows.Next() {
		var product Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Price, &product.Stock, &product.Active); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		items = append(items, product)
	}
	return items, rows.Err()
}

func (s *Service) Restock(ctx context.Context, tenantID, productID string, addStock int, active *bool) error {
	if addStock < 0 {
		return fmt.Errorf("tambahan stok tidak boleh negatif")
	}
	tag, err := s.db.Exec(ctx, `
        UPDATE canteen_products
        SET stock = stock + $3, active = COALESCE($4, active), updated_at = now()
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, productID, addStock, active)
	if err != nil {
		return fmt.Errorf("restock: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type SaleItem struct {
	ProductID string `json:"product_id"`
	Qty       int    `json:"qty"`
}

type SaleLine struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Qty       int     `json:"qty"`
	Price     float64 `json:"price"`
}

type Sale struct {
	ID        string     `json:"id"`
	Total     float64    `json:"total"`
	PaidWith  string     `json:"paid_with"`
	Items     []SaleLine `json:"items"`
	SoldAt    string     `json:"sold_at"`
}

// RecordSale prices items server-side from the product table, checks stock,
// decrements it, and stores the sale atomically.
func (s *Service) RecordSale(ctx context.Context, tenantID, buyerStudentID, paidWith, userID string, items []SaleItem) (*Sale, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("items tidak boleh kosong")
	}
	if paidWith != "cash" && paidWith != "card" {
		paidWith = "cash"
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	sale := &Sale{PaidWith: paidWith, Items: []SaleLine{}}
	for _, item := range items {
		if item.Qty <= 0 {
			return nil, fmt.Errorf("qty harus > 0")
		}
		var name string
		var price float64
		err := tx.QueryRow(ctx, `
            UPDATE canteen_products SET stock = stock - $3, updated_at = now()
            WHERE tenant_id = $1::uuid AND id = $2::uuid AND active AND stock >= $3
            RETURNING name, price::float8`,
			tenantID, item.ProductID, item.Qty).Scan(&name, &price)
		if err != nil {
			return nil, fmt.Errorf("stok tidak cukup / produk tidak ditemukan")
		}
		sale.Total += price * float64(item.Qty)
		sale.Items = append(sale.Items, SaleLine{
			ProductID: item.ProductID, Name: name, Qty: item.Qty, Price: price,
		})
	}

	itemsJSON, err := jsonMarshal(sale.Items)
	if err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `
        INSERT INTO canteen_sales (tenant_id, buyer_student_id, total, paid_with, items, recorded_by)
        VALUES ($1::uuid, NULLIF($2, '')::uuid, $3, $4, $5::jsonb, NULLIF($6, '')::uuid)
        RETURNING id::text, to_char(sold_at, 'YYYY-MM-DD HH24:MI')`,
		tenantID, buyerStudentID, sale.Total, paidWith, itemsJSON, userID).
		Scan(&sale.ID, &sale.SoldAt)
	if err != nil {
		return nil, fmt.Errorf("record sale: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return sale, nil
}

func (s *Service) ListSales(ctx context.Context, tenantID, date string) ([]Sale, error) {
	condition := ""
	args := []any{tenantID}
	if date != "" {
		condition = " AND sold_at::date = $2::date"
		args = append(args, date)
	}
	rows, err := s.db.Query(ctx, `
        SELECT id::text, total::float8, paid_with, items::text, to_char(sold_at, 'YYYY-MM-DD HH24:MI')
        FROM canteen_sales WHERE tenant_id = $1::uuid`+condition+`
        ORDER BY sold_at DESC LIMIT 200`, args...)
	if err != nil {
		return nil, fmt.Errorf("list sales: %w", err)
	}
	defer rows.Close()

	items := []Sale{}
	for rows.Next() {
		var sale Sale
		var itemsJSON string
		if err := rows.Scan(&sale.ID, &sale.Total, &sale.PaidWith, &itemsJSON, &sale.SoldAt); err != nil {
			return nil, fmt.Errorf("scan sale: %w", err)
		}
		if err := jsonUnmarshal([]byte(itemsJSON), &sale.Items); err != nil {
			sale.Items = []SaleLine{}
		}
		items = append(items, sale)
	}
	return items, rows.Err()
}

// ---------- Surat & Arsip ----------

type Letter struct {
	ID           string  `json:"id"`
	Direction    string  `json:"direction"`
	Number       string  `json:"number"`
	LetterDate   string  `json:"letter_date"`
	Subject      string  `json:"subject"`
	Correspondent *string `json:"correspondent"`
	Summary      *string `json:"summary"`
	AttachmentKey *string `json:"attachment_key"`
}

func (s *Service) AddLetter(ctx context.Context, tenantID, direction, number, letterDate, subject, correspondent, summary, attachmentKey, userID string) (*Letter, error) {
	if direction != "in" && direction != "out" {
		return nil, fmt.Errorf("direction must be in or out")
	}
	if number == "" || subject == "" || letterDate == "" {
		return nil, fmt.Errorf("number, subject, dan letter_date wajib diisi")
	}

	letter := &Letter{Direction: direction, Number: number, LetterDate: letterDate, Subject: subject}
	err := s.db.QueryRow(ctx, `
        INSERT INTO letters (tenant_id, direction, number, letter_date, subject, correspondent, summary, attachment_key, created_by)
        VALUES ($1::uuid, $2, $3, $4::date, $5, NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, '')::uuid)
        RETURNING id::text`,
		tenantID, direction, number, letterDate, subject, correspondent, summary, attachmentKey, userID).
		Scan(&letter.ID)
	if err != nil {
		return nil, fmt.Errorf("add letter: %w", err)
	}
	if correspondent != "" {
		letter.Correspondent = &correspondent
	}
	if summary != "" {
		letter.Summary = &summary
	}
	if attachmentKey != "" {
		letter.AttachmentKey = &attachmentKey
	}
	return letter, nil
}

func (s *Service) ListLetters(ctx context.Context, tenantID, direction string) ([]Letter, error) {
	condition := ""
	args := []any{tenantID}
	if direction == "in" || direction == "out" {
		condition = " AND direction = $2"
		args = append(args, direction)
	}
	rows, err := s.db.Query(ctx, `
        SELECT id::text, direction, number, letter_date::text, subject, correspondent, summary, attachment_key
        FROM letters WHERE tenant_id = $1::uuid`+condition+`
        ORDER BY letter_date DESC, created_at DESC LIMIT 200`, args...)
	if err != nil {
		return nil, fmt.Errorf("list letters: %w", err)
	}
	defer rows.Close()

	items := []Letter{}
	for rows.Next() {
		var letter Letter
		if err := rows.Scan(&letter.ID, &letter.Direction, &letter.Number, &letter.LetterDate,
			&letter.Subject, &letter.Correspondent, &letter.Summary, &letter.AttachmentKey); err != nil {
			return nil, fmt.Errorf("scan letter: %w", err)
		}
		items = append(items, letter)
	}
	return items, rows.Err()
}
