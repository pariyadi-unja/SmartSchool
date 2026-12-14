package auth

import (
	"testing"
	"time"
)

func TestIssueAndParseAccess(t *testing.T) {
	issuer := NewTokenIssuer("unit-test-secret")
	token, err := issuer.IssueAccess("user-1", "tenant-1", []string{"guru"}, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccess: %v", err)
	}

	claims, err := issuer.ParseAccess(token)
	if err != nil {
		t.Fatalf("ParseAccess: %v", err)
	}
	if claims.Subject != "user-1" || claims.TenantID != "tenant-1" {
		t.Fatalf("claims mismatch: subject=%s tenant=%s", claims.Subject, claims.TenantID)
	}
	if len(claims.Roles) != 1 || claims.Roles[0] != "guru" {
		t.Fatalf("roles mismatch: %v", claims.Roles)
	}
}

func TestParseAccessRejectsExpired(t *testing.T) {
	issuer := NewTokenIssuer("unit-test-secret")
	token, err := issuer.IssueAccess("user-1", "tenant-1", nil, -time.Minute)
	if err != nil {
		t.Fatalf("IssueAccess: %v", err)
	}
	if _, err := issuer.ParseAccess(token); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestParseAccessRejectsWrongSecret(t *testing.T) {
	issuer := NewTokenIssuer("secret-a")
	token, err := issuer.IssueAccess("user-1", "tenant-1", nil, time.Minute)
	if err != nil {
		t.Fatalf("IssueAccess: %v", err)
	}
	other := NewTokenIssuer("secret-b")
	if _, err := other.ParseAccess(token); err == nil {
		t.Fatal("token signed with different secret accepted")
	}
}
