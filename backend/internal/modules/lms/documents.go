package lms

import (
	"context"
	"fmt"
)

type TeachingDoc struct {
	ID           string  `json:"id"`
	Kind         string  `json:"kind"`
	Title        string  `json:"title"`
	DocDate      string  `json:"doc_date"`
	Content      string  `json:"content"`
	AttachmentKey *string `json:"attachment_key"`
	CreatedAt    string  `json:"created_at"`
}

func (s *Service) AddTeachingDoc(ctx context.Context, tenantID, assignmentID, kind, title, docDate, content, attachmentKey, userID string) (*TeachingDoc, error) {
	if kind != "rpp" && kind != "jurnal" {
		return nil, fmt.Errorf("kind must be rpp or jurnal")
	}
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}

	doc := &TeachingDoc{Kind: kind, Title: title, DocDate: docDate, Content: content}
	err := s.db.QueryRow(ctx, `
        INSERT INTO teaching_documents
            (tenant_id, teaching_assignment_id, kind, title, doc_date, content, attachment_key, created_by)
        SELECT $1::uuid, $2::uuid, $3, $4, NULLIF($5, '')::date, NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, '')::uuid
        WHERE EXISTS (SELECT 1 FROM teaching_assignments a
                      WHERE a.tenant_id = $1::uuid AND a.id = $2::uuid)
        RETURNING id::text, to_char(created_at, 'YYYY-MM-DD HH24:MI')`,
		tenantID, assignmentID, kind, title, docDate, content, attachmentKey, userID).
		Scan(&doc.ID, &doc.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("assignment not found")
	}
	if attachmentKey != "" {
		doc.AttachmentKey = &attachmentKey
	}
	return doc, nil
}

func (s *Service) ListTeachingDocs(ctx context.Context, tenantID, assignmentID, kind string) ([]TeachingDoc, error) {
	condition := ""
	args := []any{tenantID, assignmentID}
	if kind != "" {
		args = append(args, kind)
		condition = " AND kind = $3"
	}

	rows, err := s.db.Query(ctx, `
        SELECT id::text, kind, title, COALESCE(doc_date::text, ''), COALESCE(content, ''),
               attachment_key, to_char(created_at, 'YYYY-MM-DD HH24:MI')
        FROM teaching_documents
        WHERE tenant_id = $1::uuid AND teaching_assignment_id = $2::uuid`+condition+`
        ORDER BY doc_date DESC NULLS LAST, created_at DESC`,
		args...)
	if err != nil {
		return nil, fmt.Errorf("list teaching docs: %w", err)
	}
	defer rows.Close()

	items := []TeachingDoc{}
	for rows.Next() {
		var doc TeachingDoc
		if err := rows.Scan(&doc.ID, &doc.Kind, &doc.Title, &doc.DocDate, &doc.Content,
			&doc.AttachmentKey, &doc.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan teaching doc: %w", err)
		}
		items = append(items, doc)
	}
	return items, rows.Err()
}

func (s *Service) DeleteTeachingDoc(ctx context.Context, tenantID, docID string) error {
	tag, err := s.db.Exec(ctx,
		`DELETE FROM teaching_documents WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, docID)
	if err != nil {
		return fmt.Errorf("delete teaching doc: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
