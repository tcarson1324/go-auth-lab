package main

import (
	"database/sql"
	"errors"
	"go-auth-lab/internal/testutil"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"fmt"
)

func TestDeleteNoteMissingCSRFIntegration(t *testing.T) {
	db := testutil.SetupTestDB(t)
	userID := testutil.CreateTestUser(t, db)
	noteID := testutil.CreateTestNote(t, db, userID)
	token, _ := testutil.CreateTestSession(t, db, userID)

	router := NewRouter(db)

	// Create a POST request without a CSRF token.
	form := url.Values{}
	form.Set("note_id", strconv.FormatInt(noteID, 10))

	req := httptest.NewRequest(
		http.MethodPost,
		"/notes/delete",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Attach a valid authentication cookie.
	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: token,
	})

	recorder := httptest.NewRecorder()

	// Execute the request through the router.
	router.ServeHTTP(recorder, req)

	// Verify that CSRF protection rejected the request.
	if recorder.Code != http.StatusForbidden {
		t.Errorf(
			"expected status 403, got %d",
			recorder.Code,
		)
	}

	// Verify the note still exists in PostgreSQL.
	var content string

	err := db.QueryRow(`
		SELECT content
		FROM notes
		WHERE id = $1 AND user_id = $2
	`, noteID, userID).Scan(&content)

	if err != nil {
		t.Fatalf("could not retrieve note after rejected request: %v", err)
	}

	if content != "This is a test note" {
		t.Errorf("expected original note content, got %q", content)
	}
}

func TestDeleteNoteValidCSRFIntegration(t *testing.T) {
	var csrfToken string
	db := testutil.SetupTestDB(t)
	userID := testutil.CreateTestUser(t, db)
	noteID := testutil.CreateTestNote(t, db, userID)
	token, tokenHash := testutil.CreateTestSession(t, db, userID)
	query := `
	SELECT csrf_token
	FROM sessions
	WHERE token_hash = $1
	`
	ID := strconv.FormatInt(noteID, 10)
	result := db.QueryRow(query, tokenHash)
	err := result.Scan(&csrfToken)
	if err != nil {
		t.Fatalf("database error: %v", err)
	}
	req := httptest.NewRequest(
		http.MethodPost,
		"/notes/delete",
		strings.NewReader("note_id="+ID+"&csrf_token="+csrfToken),
	)
	req.AddCookie(&http.Cookie{
		Name:  "session",
		Value: token,
	})
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router := NewRouter(db)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusSeeOther {
		t.Errorf("expected status code 303, got %v", recorder.Code)
	}
	var content string

	err = db.QueryRow(`
		SELECT content
		FROM notes
		WHERE id = $1 AND user_id = $2
	`, noteID, userID).Scan(&content)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected note to be deleted, got database result: %v", err)
	}
}
func TestLoginRateLimitIntegration(t *testing.T) {
	db := testutil.SetupTestDB(t)
	router := NewRouter(db)

	// First five attempts should reach the login handler.
	for i := 0; i < 5; i++ {
		recorder := httptest.NewRecorder()

		req := httptest.NewRequest(
			http.MethodPost,
			"/login",
			strings.NewReader("password attempt"),
		)

		req.Header.Set("Content-Type", "text/plain; charset=utf-8")

		// Same IP, different port on every request.
		req.RemoteAddr = fmt.Sprintf("192.0.2.10:%d", 10000+i)

		router.ServeHTTP(recorder, req)

		fmt.Printf("Attempt %d: status %d\n", i+1, recorder.Code)

		if recorder.Code == http.StatusTooManyRequests {
			t.Fatalf(
				"attempt %d was unexpectedly rate limited",
				i+1,
			)
		}
	}

	// Sixth attempt should be rejected.
	recorder := httptest.NewRecorder()

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader("password attempt"),
	)

	req.Header.Set("Content-Type", "text/plain; charset=utf-8")

	// Same IP again, with another different port.
	req.RemoteAddr = "192.0.2.10:10005"

	router.ServeHTTP(recorder, req)

	fmt.Printf("Attempt 6: status %d\n", recorder.Code)

	if recorder.Code != http.StatusTooManyRequests {
		t.Errorf(
			"expected status 429 on sixth attempt, got %d",
			recorder.Code,
		)
	}
}
