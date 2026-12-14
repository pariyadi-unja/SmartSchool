package people

import (
	"strings"
	"testing"
)

func TestParseStudentRowsValid(t *testing.T) {
	body := "nis,full_name,gender,birth_date\n" +
		"1001,Ahmad Faiz,L,2010-05-01\n" +
		`1002,"Siti, Nurhaliza",P,2010-08-15` + "\n" +
		"1003,Budi\n" // optional columns omitted

	rows, rowErrors, err := parseStudentRows(strings.NewReader(body))
	if err != nil {
		t.Fatalf("parseStudentRows: %v", err)
	}
	if len(rowErrors) != 0 {
		t.Fatalf("unexpected row errors: %v", rowErrors)
	}
	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}
	if rows[0].NIS != "1001" || rows[0].FullName != "Ahmad Faiz" || rows[0].Gender != "L" {
		t.Fatalf("row 0 mismatch: %+v", rows[0])
	}
	if rows[1].FullName != "Siti, Nurhaliza" {
		t.Fatalf("quoted name not parsed: %+v", rows[1])
	}
	if rows[2].Gender != "" || rows[2].BirthDate != "" {
		t.Fatalf("optional fields should be empty: %+v", rows[2])
	}
}

func TestParseStudentRowsErrorsAndNoHeader(t *testing.T) {
	body := "1001,Ahmad Faiz\n" + // no header: first line treated as data
		"1003\n" // invalid: single column

	rows, rowErrors, err := parseStudentRows(strings.NewReader(body))
	if err != nil {
		t.Fatalf("parseStudentRows: %v", err)
	}
	if len(rows) != 1 || rows[0].NIS != "1001" {
		t.Fatalf("expected first data line without header, got rows=%+v", rows)
	}
	if len(rowErrors) != 1 || rowErrors[0].Line != 2 {
		t.Fatalf("expected one error on line 2, got %+v", rowErrors)
	}
}

func TestParseStudentRowsSkipsHeaderCaseInsensitive(t *testing.T) {
	body := "NIS,FULL NAME\n1001,Ahmad\n"
	rows, rowErrors, err := parseStudentRows(strings.NewReader(body))
	if err != nil {
		t.Fatalf("parseStudentRows: %v", err)
	}
	if len(rows) != 1 || len(rowErrors) != 0 {
		t.Fatalf("header not skipped: rows=%+v errors=%+v", rows, rowErrors)
	}
}
