package response

import (
	"errors"
	"net/http"
	"testing"

	myerror "github.com/CRS-Project/crs-backend/internal/pkg/error"
)

// TestNewFailedHidesRawErrorsFromNonMyError covers the error-leakage fix
// found during the rate-limiting/CORS/error-leakage audit: any error not
// wrapped in myerror.Error (e.g. a raw GORM/Postgres error) used to be sent
// verbatim to the client via the "error" field, potentially exposing table
// or constraint names. Such errors must now be replaced with the generic
// ErrGeneral message; only myerror.Error's own deliberately-clean message
// may reach the client.
func TestNewFailedHidesRawErrorsFromNonMyError(t *testing.T) {
	rawErr := errors.New(`ERROR: duplicate key value violates unique constraint "users_email_key" (SQLSTATE 23505)`)

	res := NewFailed("failed create account", rawErr)

	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected default status 500, got %d", res.StatusCode)
	}
	if res.Error != myerror.ErrGeneral.Error() {
		t.Fatalf("expected the generic error message, got %q (raw error leaked)", res.Error)
	}
}

func TestNewFailedPassesThroughMyError(t *testing.T) {
	myErr := myerror.New("email or password invalid", http.StatusBadRequest)

	res := NewFailed("failed login", myErr)

	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d from myerror.Error, got %d", http.StatusBadRequest, res.StatusCode)
	}
	if res.Error != "email or password invalid" {
		t.Fatalf("expected myerror.Error's own message to pass through, got %q", res.Error)
	}
}
