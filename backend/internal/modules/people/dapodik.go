package people

import (
	"bufio"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"time"
)

// ============ Impor CSV Dapodik — Siswa ============

// newDapodikCSVReader membuat reader CSV yang mendeteksi pemisah: titik koma
// (ekspor Dapodik/Excel Indonesia) atau koma (CSV standar).
func newDapodikCSVReader(body io.Reader) *csv.Reader {
	buffered := bufio.NewReader(body)
	reader := csv.NewReader(buffered)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	if firstLine, _ := buffered.Peek(2048); len(firstLine) > 0 {
		line := string(firstLine)
		if idx := strings.IndexByte(line, '\n'); idx >= 0 {
			line = line[:idx]
		}
		if strings.Contains(line, ";") && !strings.Contains(line, ",") {
			reader.Comma = ';'
		}
	}
	return reader
}

func timeParse(layout, value string) (time.Time, error) {
	return time.Parse(layout, value)
}

// dapodikStudentRows membaca CSV ber-header fleksibel (nama kolom Dapodik
// maupun nama internal). Kolom yang dikenali: nisn, nis, nama, jenis_kelamin,
// tanggal_lahir, rombel.
func dapodikStudentRows(body io.Reader) ([]map[string]string, []ImportRowError, error) {
	reader := newDapodikCSVReader(body)

	headerIndex := map[string]int{}
	var rows []map[string]string
	var rowErrors []ImportRowError
	line := 0
	headerSeen := false

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("parse CSV: %w", err)
		}
		line++

		if !headerSeen {
			headerSeen = true
			for i, col := range record {
				headerIndex[normalizeHeader(col)] = i
			}
			if len(headerIndex) == 0 || !hasAny(headerIndex, "nama", "name", "nama_lengkap", "full_name") {
				// Tanpa header yang dikenali: anggap belum ada header (format posisi).
				headerIndex = map[string]int{"nisn": 0, "nis": 1, "nama": 2, "jenis_kelamin": 3, "tanggal_lahir": 4, "rombel": 5}
				// proses baris ini sebagai data
			} else {
				continue
			}
		}

		row := map[string]string{}
		for key, idx := range headerIndex {
			if idx < len(record) {
				row[key] = strings.TrimSpace(record[idx])
			}
		}
		if row["nama"] == "" && row["name"] == "" && row["nama_lengkap"] == "" && row["full_name"] == "" {
			rowErrors = append(rowErrors, ImportRowError{Line: line, Reason: "nama kosong"})
			continue
		}
		rows = append(rows, row)
	}
	return rows, rowErrors, nil
}

func normalizeHeader(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, "-", "_")
	return s
}

func hasAny(m map[string]int, keys ...string) bool {
	for _, k := range keys {
		if _, ok := m[k]; ok {
			return true
		}
	}
	return false
}

func pick(row map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(row[k]); v != "" {
			return v
		}
	}
	return ""
}

func normalizeGender(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "L", "LAKI-LAKI", "LAKI LAKI", "LAKI":
		return "L"
	case "P", "PEREMPUAN":
		return "P"
	}
	return ""
}

// normalizeDate mencoba format umum Dapodik (DD-MM-YYYY, YYYY-MM-DD, DD/MM/YYYY).
func normalizeDate(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	for _, layout := range []string{"2006-01-02", "02-01-2006", "02/01/2006", "2-1-2006", "2/1/2006"} {
		if t, err := timeParse(layout, raw); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return ""
}

// ImportDapodikStudentsCSV meng-upsert siswa dari ekspor Dapodik berdasarkan
// NISN (fallback NIS) dan mendaftarkan ke rombel pada semester aktif bila
// kolom rombel diisi.
func (s *Service) ImportDapodikStudentsCSV(ctx context.Context, tenantID string, body io.Reader) (*ImportResult, error) {
	rows, rowErrors, err := dapodikStudentRows(body)
	if err != nil {
		return nil, err
	}

	result := &ImportResult{Errors: rowErrors}
	for _, row := range rows {
		nisn := pick(row, "nisn")
		nis := pick(row, "nis", "nis_lokal", "nislokal")
		nama := pick(row, "nama", "name", "nama_lengkap", "full_name")
		gender := normalizeGender(pick(row, "jenis_kelamin", "jk", "l/p", "gender"))
		birth := normalizeDate(pick(row, "tanggal_lahir", "tgl_lahir", "birth_date"))
		rombel := pick(row, "rombel", "kelas", "nama_rombel")

		if nisn == "" && nis == "" {
			result.Errors = append(result.Errors, ImportRowError{Reason: fmt.Sprintf("%s: nisn dan nis kosong", nama)})
			continue
		}
		if nis == "" {
			nis = nisn
		}

		existingID, err := s.findDapodikStudent(ctx, tenantID, nisn, nis)
		if err != nil {
			result.Errors = append(result.Errors, ImportRowError{Reason: fmt.Sprintf("%s: %v", nama, err)})
			continue
		}

		var studentID string
		if existingID != "" {
			studentID = existingID
			_, err = s.db.Exec(ctx, `
                UPDATE students SET
                    full_name = $3,
                    gender = COALESCE(NULLIF($4, ''), gender),
                    birth_date = COALESCE(NULLIF($5, '')::date, birth_date),
                    nisn = COALESCE(NULLIF($6, ''), nisn),
                    updated_at = now()
                WHERE tenant_id = $1::uuid AND id = $2::uuid`,
				tenantID, studentID, nama, gender, birth, nisn)
			if err != nil {
				result.Errors = append(result.Errors, ImportRowError{Reason: fmt.Sprintf("%s: %v", nama, err)})
				continue
			}
			result.Updated++
		} else {
			err = s.db.QueryRow(ctx, `
                INSERT INTO students (tenant_id, nis, nisn, full_name, gender, birth_date)
                VALUES ($1::uuid, $2, NULLIF($3, ''), $4, NULLIF($5, ''), NULLIF($6, '')::date)
                RETURNING id::text`,
				tenantID, nis, nisn, nama, gender, birth).Scan(&studentID)
			if err != nil {
				result.Errors = append(result.Errors, ImportRowError{Reason: fmt.Sprintf("%s: %v", nama, err)})
				continue
			}
			result.Created++
		}

		if rombel != "" {
			enrolled, err := s.enrollByRombelName(ctx, tenantID, studentID, rombel)
			if err != nil {
				result.Errors = append(result.Errors, ImportRowError{Reason: fmt.Sprintf("%s: rombel %s: %v", nama, rombel, err)})
			} else if enrolled {
				result.Enrolled++
			}
		}
	}
	return result, nil
}

func (s *Service) findDapodikStudent(ctx context.Context, tenantID, nisn, nis string) (string, error) {
	var id string
	var err error
	if nisn != "" {
		err = s.db.QueryRow(ctx, `
            SELECT id::text FROM students
            WHERE tenant_id = $1::uuid AND deleted_at IS NULL AND (nisn = $2 OR nis = $3)
            ORDER BY (nisn = $2) DESC LIMIT 1`,
			tenantID, nisn, nis).Scan(&id)
	} else {
		err = s.db.QueryRow(ctx, `
            SELECT id::text FROM students
            WHERE tenant_id = $1::uuid AND deleted_at IS NULL AND nis = $2 LIMIT 1`,
			tenantID, nis).Scan(&id)
	}
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return "", nil
		}
		return "", err
	}
	return id, nil
}

func (s *Service) enrollByRombelName(ctx context.Context, tenantID, studentID, rombel string) (bool, error) {
	// Cari rombel di semester aktif berdasarkan nama; daftarkan bila belum punya rombel semester itu.
	tag, err := s.db.Exec(ctx, `
        INSERT INTO student_enrollments (tenant_id, student_id, class_group_id)
        SELECT $1::uuid, $2::uuid, g.id
        FROM class_groups g
        JOIN semesters sem ON sem.id = g.semester_id AND sem.tenant_id = g.tenant_id
        WHERE g.tenant_id = $1::uuid AND lower(g.name) = lower($3) AND sem.is_active
          AND NOT EXISTS (
              SELECT 1 FROM student_enrollments e
              JOIN class_groups g2 ON g2.id = e.class_group_id AND g2.tenant_id = e.tenant_id
              WHERE e.tenant_id = $1::uuid AND e.student_id = $2::uuid AND g2.semester_id = sem.id
          )
        LIMIT 1`,
		tenantID, studentID, rombel)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// ============ Impor CSV Dapodik — Guru ============

func (s *Service) ImportDapodikTeachersCSV(ctx context.Context, tenantID string, body io.Reader) (*ImportResult, error) {
	reader := newDapodikCSVReader(body)

	result := &ImportResult{Errors: []ImportRowError{}}
	line := 0
	headerIndex := map[string]int{}
	headerSeen := false

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse CSV: %w", err)
		}
		line++

		if !headerSeen {
			headerSeen = true
			for i, col := range record {
				headerIndex[normalizeHeader(col)] = i
			}
			if hasAny(headerIndex, "nama", "name", "nama_lengkap", "full_name") {
				continue
			}
			headerIndex = map[string]int{"nuptk": 0, "nip": 1, "nama": 2}
		}

		row := map[string]string{}
		for key, idx := range headerIndex {
			if idx < len(record) {
				row[key] = strings.TrimSpace(record[idx])
			}
		}
		nuptk := pick(row, "nuptk")
		nip := pick(row, "nip")
		nama := pick(row, "nama", "name", "nama_lengkap", "full_name")
		if nama == "" {
			result.Errors = append(result.Errors, ImportRowError{Line: line, Reason: "nama kosong"})
			continue
		}
		if nuptk == "" && nip == "" {
			result.Errors = append(result.Errors, ImportRowError{Line: line, Reason: fmt.Sprintf("%s: nuptk dan nip kosong", nama)})
			continue
		}

		var existingID string
		var lookupErr error
		if nuptk != "" {
			lookupErr = s.db.QueryRow(ctx, `
                SELECT id::text FROM teachers
                WHERE tenant_id = $1::uuid AND deleted_at IS NULL AND (nuptk = $2 OR (nip IS NOT NULL AND nip = $3))
                ORDER BY (nuptk = $2) DESC LIMIT 1`,
				tenantID, nuptk, nip).Scan(&existingID)
		} else {
			lookupErr = s.db.QueryRow(ctx, `
                SELECT id::text FROM teachers
                WHERE tenant_id = $1::uuid AND deleted_at IS NULL AND nip = $2 LIMIT 1`,
				tenantID, nip).Scan(&existingID)
		}
		exists := lookupErr == nil
		if lookupErr != nil && !strings.Contains(lookupErr.Error(), "no rows") {
			result.Errors = append(result.Errors, ImportRowError{Line: line, Reason: lookupErr.Error()})
			continue
		}

		if exists {
			if _, err := s.db.Exec(ctx, `
                UPDATE teachers SET full_name = $3,
                    nuptk = COALESCE(NULLIF($4, ''), nuptk),
                    nip = COALESCE(NULLIF($5, ''), nip),
                    updated_at = now()
                WHERE tenant_id = $1::uuid AND id = $2::uuid`,
				tenantID, existingID, nama, nuptk, nip); err != nil {
				result.Errors = append(result.Errors, ImportRowError{Line: line, Reason: err.Error()})
				continue
			}
			result.Updated++
		} else {
			if _, err := s.db.Exec(ctx, `
                INSERT INTO teachers (tenant_id, nip, nuptk, full_name)
                VALUES ($1::uuid, NULLIF($2, ''), NULLIF($3, ''), $4)`,
				tenantID, nip, nuptk, nama); err != nil {
				result.Errors = append(result.Errors, ImportRowError{Line: line, Reason: err.Error()})
				continue
			}
			result.Created++
		}
	}
	return result, nil
}

// ============ Ekspor CSV Dapodik ============

func csvEscape(value string) string {
	value = strings.ReplaceAll(value, `"`, `""`)
	if strings.ContainsAny(value, `,;"`+"\n") {
		return `"` + value + `"`
	}
	return value
}

// ExportDapodikStudentsCSV menghasilkan CSV ber-header gaya Dapodik
// (semikolon pemisah agar ramah Excel Indonesia).
func (s *Service) ExportDapodikStudentsCSV(ctx context.Context, tenantID string) (string, error) {
	rows, err := s.db.Query(ctx, `
        SELECT COALESCE(st.nisn, ''), st.nis, st.full_name,
               COALESCE(CASE st.gender WHEN 'L' THEN 'Laki-laki' WHEN 'P' THEN 'Perempuan' END, ''),
               COALESCE(to_char(st.birth_date, 'DD-MM-YYYY'), ''),
               COALESCE((SELECT g.name FROM student_enrollments e
                         JOIN class_groups g ON g.id = e.class_group_id AND g.tenant_id = e.tenant_id
                         JOIN semesters sem ON sem.id = g.semester_id AND sem.tenant_id = g.tenant_id
                         WHERE e.tenant_id = st.tenant_id AND e.student_id = st.id AND sem.is_active
                         LIMIT 1), ''),
               st.status
        FROM students st
        WHERE st.tenant_id = $1::uuid AND st.deleted_at IS NULL
        ORDER BY st.full_name`, tenantID)
	if err != nil {
		return "", fmt.Errorf("export students: %w", err)
	}
	defer rows.Close()

	var b strings.Builder
	b.WriteString("nisn;nis;nama;jenis_kelamin;tanggal_lahir;rombel;status\n")
	for rows.Next() {
		var nisn, nis, nama, gender, birth, rombel, status string
		if err := rows.Scan(&nisn, &nis, &nama, &gender, &birth, &rombel, &status); err != nil {
			return "", fmt.Errorf("scan export student: %w", err)
		}
		b.WriteString(strings.Join([]string{nisn, nis, nama, gender, birth, rombel, status}, ";") + "\n")
	}
	return b.String(), rows.Err()
}

func (s *Service) ExportDapodikTeachersCSV(ctx context.Context, tenantID string) (string, error) {
	rows, err := s.db.Query(ctx, `
        SELECT COALESCE(nuptk, ''), COALESCE(nip, ''), full_name, status
        FROM teachers
        WHERE tenant_id = $1::uuid AND deleted_at IS NULL
        ORDER BY full_name`, tenantID)
	if err != nil {
		return "", fmt.Errorf("export teachers: %w", err)
	}
	defer rows.Close()

	var b strings.Builder
	b.WriteString("nuptk;nip;nama;status\n")
	for rows.Next() {
		var nuptk, nip, nama, status string
		if err := rows.Scan(&nuptk, &nip, &nama, &status); err != nil {
			return "", fmt.Errorf("scan export teacher: %w", err)
		}
		b.WriteString(strings.Join([]string{nuptk, nip, nama, status}, ";") + "\n")
	}
	return b.String(), rows.Err()
}
