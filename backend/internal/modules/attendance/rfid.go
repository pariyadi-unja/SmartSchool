package attendance

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ============ Perangkat RFID ============

type Device struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Location   *string `json:"location"`
	Status     string  `json:"status"`
	LastSeenAt *string `json:"last_seen_at"`
	CreatedAt  string  `json:"created_at"`
}

// CreateDevice mendaftarkan perangkat baru; device_key plaintext hanya
// dikembalikan sekali saat pembuatan/rotasi.
func (s *Service) CreateDevice(ctx context.Context, tenantID, name, location string) (*Device, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, "", fmt.Errorf("name is required")
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return nil, "", fmt.Errorf("generate device key: %w", err)
	}
	key := "ssd_" + hex.EncodeToString(raw)

	device := &Device{Name: name, Status: "active"}
	err := s.db.QueryRow(ctx, `
        INSERT INTO attendance_devices (tenant_id, name, location, key_hash)
        VALUES ($1::uuid, $2, NULLIF($3, ''), $4)
        RETURNING id::text, to_char(created_at, 'YYYY-MM-DD HH24:MI')`,
		tenantID, name, location, hashDeviceKey(key)).
		Scan(&device.ID, &device.CreatedAt)
	if err != nil {
		return nil, "", fmt.Errorf("create device: %w", err)
	}
	if location != "" {
		device.Location = &location
	}
	return device, key, nil
}

func (s *Service) ListDevices(ctx context.Context, tenantID string) ([]Device, error) {
	rows, err := s.db.Query(ctx, `
        SELECT id::text, name, location, status,
               to_char(last_seen_at, 'YYYY-MM-DD HH24:MI'),
               to_char(created_at, 'YYYY-MM-DD HH24:MI')
        FROM attendance_devices
        WHERE tenant_id = $1::uuid
        ORDER BY name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	items := []Device{}
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.ID, &d.Name, &d.Location, &d.Status, &d.LastSeenAt, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (s *Service) SetDeviceStatus(ctx context.Context, tenantID, deviceID, status string) error {
	if status != "active" && status != "inactive" {
		return fmt.Errorf("status must be active or inactive")
	}
	tag, err := s.db.Exec(ctx, `
        UPDATE attendance_devices SET status = $3, updated_at = now()
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, deviceID, status)
	if err != nil {
		return fmt.Errorf("set device status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) RotateDeviceKey(ctx context.Context, tenantID, deviceID string) (string, error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate device key: %w", err)
	}
	key := "ssd_" + hex.EncodeToString(raw)
	tag, err := s.db.Exec(ctx, `
        UPDATE attendance_devices SET key_hash = $3, updated_at = now()
        WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, deviceID, hashDeviceKey(key))
	if err != nil {
		return "", fmt.Errorf("rotate device key: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return "", ErrNotFound
	}
	return key, nil
}

func hashDeviceKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// ============ Kartu RFID ============

type Card struct {
	ID        string  `json:"id"`
	CardUID   string  `json:"card_uid"`
	Holder    string  `json:"holder"`
	HolderKind string `json:"holder_kind"`
	StudentID *string `json:"student_id"`
	TeacherID *string `json:"teacher_id"`
	Active    bool    `json:"active"`
}

func (s *Service) AddCard(ctx context.Context, tenantID, cardUID, studentID, teacherID string) (*Card, error) {
	cardUID = strings.ToUpper(strings.TrimSpace(cardUID))
	if cardUID == "" {
		return nil, fmt.Errorf("card_uid is required")
	}
	if (studentID == "") == (teacherID == "") {
		return nil, fmt.Errorf("isi tepat satu: student_id atau teacher_id")
	}

	card := &Card{CardUID: cardUID, Active: true}
	err := s.db.QueryRow(ctx, `
        INSERT INTO rfid_cards (tenant_id, card_uid, student_id, teacher_id)
        SELECT $1::uuid, $2, NULLIF($3, '')::uuid, NULLIF($4, '')::uuid
        WHERE (NULLIF($3, '') IS NULL OR EXISTS (SELECT 1 FROM students st
                  WHERE st.tenant_id = $1::uuid AND st.id = $3::uuid AND st.deleted_at IS NULL))
          AND (NULLIF($4, '') IS NULL OR EXISTS (SELECT 1 FROM teachers t
                  WHERE t.tenant_id = $1::uuid AND t.id = $4::uuid AND t.deleted_at IS NULL))
        RETURNING id::text`,
		tenantID, cardUID, studentID, teacherID).Scan(&card.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("siswa/guru tidak ditemukan")
		}
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("kartu %s sudah terdaftar", cardUID)
		}
		return nil, fmt.Errorf("add card: %w", err)
	}
	return s.cardByID(ctx, tenantID, card.ID)
}

func (s *Service) cardByID(ctx context.Context, tenantID, id string) (*Card, error) {
	row := s.db.QueryRow(ctx, `
        SELECT c.id::text, c.card_uid,
               COALESCE(st.full_name, tch.full_name, ''),
               CASE WHEN c.student_id IS NOT NULL THEN 'siswa' ELSE 'guru' END,
               c.student_id::text, c.teacher_id::text, c.active
        FROM rfid_cards c
        LEFT JOIN students st ON st.id = c.student_id AND st.tenant_id = c.tenant_id
        LEFT JOIN teachers tch ON tch.id = c.teacher_id AND tch.tenant_id = c.tenant_id
        WHERE c.tenant_id = $1::uuid AND c.id = $2::uuid`, tenantID, id)
	var card Card
	if err := row.Scan(&card.ID, &card.CardUID, &card.Holder, &card.HolderKind,
		&card.StudentID, &card.TeacherID, &card.Active); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("load card: %w", err)
	}
	return &card, nil
}

func (s *Service) ListCards(ctx context.Context, tenantID string) ([]Card, error) {
	rows, err := s.db.Query(ctx, `
        SELECT c.id::text, c.card_uid,
               COALESCE(st.full_name, tch.full_name, ''),
               CASE WHEN c.student_id IS NOT NULL THEN 'siswa' ELSE 'guru' END,
               c.student_id::text, c.teacher_id::text, c.active
        FROM rfid_cards c
        LEFT JOIN students st ON st.id = c.student_id AND st.tenant_id = c.tenant_id
        LEFT JOIN teachers tch ON tch.id = c.teacher_id AND tch.tenant_id = c.tenant_id
        WHERE c.tenant_id = $1::uuid
        ORDER BY c.card_uid`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}
	defer rows.Close()

	items := []Card{}
	for rows.Next() {
		var card Card
		if err := rows.Scan(&card.ID, &card.CardUID, &card.Holder, &card.HolderKind,
			&card.StudentID, &card.TeacherID, &card.Active); err != nil {
			return nil, fmt.Errorf("scan card: %w", err)
		}
		items = append(items, card)
	}
	return items, rows.Err()
}

func (s *Service) RemoveCard(ctx context.Context, tenantID, cardID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM rfid_cards WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, cardID)
	if err != nil {
		return fmt.Errorf("remove card: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ============ Pemrosesan tap ============

type TapResult struct {
	Result  string `json:"result"`
	Message string `json:"message"`
	Holder  string `json:"holder,omitempty"`
}

// ProcessTap adalah inti presensi RFID: satu tap kartu -> presensi siswa
// (attendance_records, method rfid) atau guru (attendance_submissions, method
// rfid). Semua tap dicatat ke rfid_taps, termasuk yang ditolak.
func (s *Service) ProcessTap(ctx context.Context, tenantID, deviceID, cardUID string) (*TapResult, error) {
	cardUID = strings.ToUpper(strings.TrimSpace(cardUID))
	if cardUID == "" {
		return nil, fmt.Errorf("card_uid is required")
	}

	var result, message, holder string
	var studentID, teacherID *string

	row := s.db.QueryRow(ctx, `
        SELECT c.student_id::text, c.teacher_id::text,
               COALESCE(st.full_name, tch.full_name, ''), c.active
        FROM rfid_cards c
        LEFT JOIN students st ON st.id = c.student_id AND st.tenant_id = c.tenant_id
        LEFT JOIN teachers tch ON tch.id = c.teacher_id AND tch.tenant_id = c.tenant_id
        WHERE c.tenant_id = $1::uuid AND c.card_uid = $2`, tenantID, cardUID)

	var active bool
	err := row.Scan(&studentID, &teacherID, &holder, &active)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		result, message = "unknown_card", "Kartu tidak dikenal"
	case err != nil:
		return nil, fmt.Errorf("find card: %w", err)
	case !active:
		result, message = "inactive_card", "Kartu dinonaktifkan"
	case studentID != nil:
		result, message, err = s.recordStudentTap(ctx, tenantID, *studentID)
		if err != nil {
			return nil, err
		}
	case teacherID != nil:
		result, message, err = s.recordTeacherTap(ctx, tenantID, *teacherID)
		if err != nil {
			return nil, err
		}
	}

	if _, logErr := s.db.Exec(ctx, `
        INSERT INTO rfid_taps (tenant_id, device_id, card_uid, student_id, teacher_id, result, message)
        VALUES ($1::uuid, NULLIF($2, '')::uuid, $3, $4::uuid, $5::uuid, $6, $7)`,
		tenantID, deviceID, cardUID, studentID, teacherID, result, message); logErr != nil {
		return nil, fmt.Errorf("log tap: %w", logErr)
	}

	return &TapResult{Result: result, Message: message, Holder: holder}, nil
}

func (s *Service) recordStudentTap(ctx context.Context, tenantID, studentID string) (string, string, error) {
	sessionID, err := s.sessionForStudent(ctx, tenantID, studentID)
	if err != nil {
		return "", "", err
	}
	if sessionID == "" {
		return "not_enrolled", "Siswa belum terdaftar di rombel semester aktif", nil
	}

	var fullName string
	if err := s.db.QueryRow(ctx, `SELECT full_name FROM students WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, studentID).Scan(&fullName); err != nil {
		return "", "", fmt.Errorf("load student: %w", err)
	}

	// Dedup: tap kedua di hari yang sama tidak menulis ulang.
	var currentStatus, currentMethod string
	err = s.db.QueryRow(ctx, `
        SELECT status, method FROM attendance_records
        WHERE tenant_id = $1::uuid AND session_id = $2::uuid AND student_id = $3::uuid`,
		tenantID, sessionID, studentID).Scan(&currentStatus, &currentMethod)
	if err == nil && currentStatus == StatusPresent && currentMethod == "rfid" {
		return "duplicate", fmt.Sprintf("%s sudah tercatat hadir hari ini", fullName), nil
	}

	if _, err := s.db.Exec(ctx, `
        INSERT INTO attendance_records (tenant_id, session_id, student_id, status, method)
        VALUES ($1::uuid, $2::uuid, $3::uuid, 'present', 'rfid')
        ON CONFLICT (tenant_id, session_id, student_id) DO UPDATE SET
            status = 'present', method = 'rfid', updated_at = now()`,
		tenantID, sessionID, studentID); err != nil {
		return "", "", fmt.Errorf("write rfid record: %w", err)
	}
	return "accepted", fmt.Sprintf("%s — hadir (RFID)", fullName), nil
}

func (s *Service) recordTeacherTap(ctx context.Context, tenantID, teacherID string) (string, string, error) {
	var fullName string
	var userID *string
	err := s.db.QueryRow(ctx, `SELECT full_name, user_id::text FROM teachers WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, teacherID).Scan(&fullName, &userID)
	if err != nil {
		return "", "", fmt.Errorf("load teacher: %w", err)
	}
	if userID == nil {
		return "unlinked_teacher", fmt.Sprintf("%s: akun guru belum tertaut (atur user_id guru)", fullName), nil
	}

	today := LocalDate(time.Now())
	var existing string
	err = s.db.QueryRow(ctx, `
        SELECT id::text FROM attendance_submissions
        WHERE tenant_id = $1::uuid AND user_id = $2::uuid
          AND local_date = $3::date AND method = 'rfid' AND result = 'accepted'
        LIMIT 1`, tenantID, *userID, today).Scan(&existing)
	if err == nil {
		return "duplicate", fmt.Sprintf("%s sudah tercatat hadir hari ini", fullName), nil
	}

	clientID := fmt.Sprintf("rfid-%s-%s", teacherID, today)
	if _, err := s.db.Exec(ctx, `
        INSERT INTO attendance_submissions
            (tenant_id, client_submission_id, user_id, method, photo_status, result, local_date)
        VALUES ($1::uuid, $2, $3::uuid, 'rfid', 'pending', 'accepted', $4::date)
        ON CONFLICT (tenant_id, client_submission_id) DO NOTHING`,
		tenantID, clientID, *userID, today); err != nil {
		return "", "", fmt.Errorf("write rfid submission: %w", err)
	}
	return "accepted", fmt.Sprintf("%s — hadir (RFID)", fullName), nil
}

// DeviceTap dipanggil endpoint publik perangkat (header X-Device-Key).
func (s *Service) DeviceTap(ctx context.Context, deviceKey, cardUID string) (*TapResult, error) {
	if deviceKey == "" {
		return nil, fmt.Errorf("device key required")
	}
	var deviceID, tenantID, status string
	err := s.db.QueryRow(ctx, `
        SELECT id::text, tenant_id::text, status FROM attendance_devices
        WHERE key_hash = $1`, hashDeviceKey(deviceKey)).Scan(&deviceID, &tenantID, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("perangkat tidak dikenal")
		}
		return nil, fmt.Errorf("load device: %w", err)
	}
	if status != "active" {
		return nil, fmt.Errorf("perangkat nonaktif")
	}
	if _, err := s.db.Exec(ctx,
		`UPDATE attendance_devices SET last_seen_at = now() WHERE id = $1::uuid`, deviceID); err != nil {
		return nil, fmt.Errorf("touch device: %w", err)
	}
	return s.ProcessTap(ctx, tenantID, deviceID, cardUID)
}

// SimulateTap memungkinkan operator menguji alur tanpa perangkat fisik.
func (s *Service) SimulateTap(ctx context.Context, tenantID, cardUID string) (*TapResult, error) {
	var deviceID string
	_ = s.db.QueryRow(ctx, `
        SELECT id::text FROM attendance_devices
        WHERE tenant_id = $1::uuid AND status = 'active'
        ORDER BY created_at LIMIT 1`, tenantID).Scan(&deviceID)
	return s.ProcessTap(ctx, tenantID, deviceID, cardUID)
}

type TapLog struct {
	ID        string  `json:"id"`
	CardUID   string  `json:"card_uid"`
	Device    string  `json:"device"`
	Holder    string  `json:"holder"`
	Result    string  `json:"result"`
	Message   string  `json:"message"`
	TappedAt  string  `json:"tapped_at"`
}

func (s *Service) ListTaps(ctx context.Context, tenantID, date string) ([]TapLog, error) {
	condition := ""
	args := []any{tenantID}
	if date != "" {
		condition = " AND t.tapped_at::date = $2::date"
		args = append(args, date)
	}
	rows, err := s.db.Query(ctx, `
        SELECT t.id::text, t.card_uid, COALESCE(d.name, 'simulasi'),
               COALESCE(st.full_name, tch.full_name, ''),
               t.result, COALESCE(t.message, ''),
               to_char(t.tapped_at, 'YYYY-MM-DD HH24:MI:SS')
        FROM rfid_taps t
        LEFT JOIN attendance_devices d ON d.id = t.device_id AND d.tenant_id = t.tenant_id
        LEFT JOIN students st ON st.id = t.student_id AND st.tenant_id = t.tenant_id
        LEFT JOIN teachers tch ON tch.id = t.teacher_id AND tch.tenant_id = t.tenant_id
        WHERE t.tenant_id = $1::uuid`+condition+`
        ORDER BY t.tapped_at DESC LIMIT 100`, args...)
	if err != nil {
		return nil, fmt.Errorf("list taps: %w", err)
	}
	defer rows.Close()

	items := []TapLog{}
	for rows.Next() {
		var tap TapLog
		if err := rows.Scan(&tap.ID, &tap.CardUID, &tap.Device, &tap.Holder,
			&tap.Result, &tap.Message, &tap.TappedAt); err != nil {
			return nil, fmt.Errorf("scan tap: %w", err)
		}
		items = append(items, tap)
	}
	return items, rows.Err()
}
