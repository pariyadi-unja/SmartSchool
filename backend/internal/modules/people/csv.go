package people

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// ImportRowError describes one failed CSV row.
type ImportRowError struct {
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

type ImportResult struct {
	Created  int              `json:"created"`
	Updated  int              `json:"updated"`
	Enrolled int              `json:"enrolled"`
	Skipped  int              `json:"skipped"`
	Errors   []ImportRowError `json:"errors"`
}

type studentRow struct {
	NIS       string
	FullName  string
	Gender    string
	BirthDate string
}

// parseStudentRows reads CSV with header: nis,full_name,gender,birth_date.
// Extra columns are ignored; a quoted full_name is supported.
func parseStudentRows(body io.Reader) ([]studentRow, []ImportRowError, error) {
	reader := csv.NewReader(body)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	var rows []studentRow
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
			if len(record) >= 1 && strings.EqualFold(strings.TrimSpace(record[0]), "nis") {
				continue
			}
		}

		if len(record) < 2 {
			rowErrors = append(rowErrors, ImportRowError{Line: line, Reason: "need at least nis and full_name"})
			continue
		}

		rows = append(rows, studentRow{
			NIS:       strings.TrimSpace(record[0]),
			FullName:  strings.TrimSpace(record[1]),
			Gender:    optionalField(record, 2),
			BirthDate: optionalField(record, 3),
		})
	}

	return rows, rowErrors, nil
}

// ImportStudentsCSV inserts parsed rows; existing NIS values are skipped so
// imports are safely re-runnable.
func (s *Service) ImportStudentsCSV(ctx context.Context, tenantID string, body io.Reader) (*ImportResult, error) {
	rows, rowErrors, err := parseStudentRows(body)
	if err != nil {
		return nil, err
	}

	result := &ImportResult{Errors: rowErrors}
	for _, row := range rows {
		if _, err := s.CreateStudent(ctx, tenantID, CreateStudentInput{
			NIS:       row.NIS,
			FullName:  row.FullName,
			Gender:    row.Gender,
			BirthDate: row.BirthDate,
		}); err != nil {
			reason := err.Error()
			if strings.Contains(reason, "already exists") {
				result.Skipped++
			} else {
				result.Errors = append(result.Errors, ImportRowError{Reason: reason})
			}
			continue
		}
		result.Created++
	}

	return result, nil
}

func optionalField(record []string, index int) string {
	if index < len(record) {
		return strings.TrimSpace(record[index])
	}
	return ""
}
