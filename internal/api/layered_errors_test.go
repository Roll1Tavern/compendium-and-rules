package api_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Roll1Tavern/compendium-and-rules/internal/api"
	"github.com/Roll1Tavern/compendium-and-rules/internal/repositories"
	"github.com/Roll1Tavern/compendium-and-rules/internal/services"
)

func respond(t *testing.T, err error) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	api.WriteError(c, err)

	var body map[string]any
	if decodeErr := json.Unmarshal(rec.Body.Bytes(), &body); decodeErr != nil {
		t.Fatalf("failed to decode JSON body: %v", decodeErr)
	}

	return rec.Code, body
}

// findSpell mimics a service: it translates repository errors and adds context.
func findSpell(id string, repoErr error) error {
	if errors.Is(repoErr, repositories.ErrNotFound) {
		return &services.NotFoundError{Resource: fmt.Sprintf("spell '%s'", id)}
	}
	if repoErr != nil {
		return fmt.Errorf("finding spell %s: %w", id, repoErr)
	}
	return nil
}

func TestServiceNotFoundMapsTo404(t *testing.T) {
	status, body := respond(t, findSpell("abc", repositories.ErrNotFound))

	if status != http.StatusNotFound {
		t.Errorf("expected 404, got %d", status)
	}
	if body["detail"] != "spell 'abc' not found" {
		t.Errorf("unexpected detail: %v", body["detail"])
	}
}

func TestServiceValidationMapsTo400(t *testing.T) {
	status, body := respond(t, &services.ValidationError{Message: "level must be between 0 and 9"})

	if status != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", status)
	}
	if body["detail"] != "level must be between 0 and 9" {
		t.Errorf("unexpected detail: %v", body["detail"])
	}
}

func TestDatabaseFailureKeepsTheCauseInTheChain(t *testing.T) {
	err := findSpell("abc", repositories.NewDatabaseError(errors.New("connection refused")))

	var dbErr *repositories.DatabaseError
	if !errors.As(err, &dbErr) {
		t.Fatalf("expected a *repositories.DatabaseError in the chain, got %v", err)
	}
	want := "finding spell abc: database error: connection refused"
	if err.Error() != want {
		t.Errorf("expected %q, got %q", want, err.Error())
	}
}

func TestDatabaseFailureMapsTo500WithoutLeakingTheCause(t *testing.T) {
	status, body := respond(t, findSpell("abc", repositories.NewDatabaseError(errors.New("connection refused"))))

	if status != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", status)
	}
	if body["detail"] != "An unexpected error occurred" {
		t.Errorf("expected safe detail, got %v", body["detail"])
	}
}

func TestWrappedAPIErrorIsWrittenAsIs(t *testing.T) {
	err := fmt.Errorf("parsing request: %w", api.APIError{Status: http.StatusBadRequest, Detail: "invalid JSON body"})

	status, body := respond(t, err)

	if status != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", status)
	}
	if body["detail"] != "invalid JSON body" {
		t.Errorf("unexpected detail: %v", body["detail"])
	}
}

func TestUnknownErrorMapsTo500(t *testing.T) {
	status, body := respond(t, errors.New("something broke"))

	if status != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", status)
	}
	if body["detail"] != "An unexpected error occurred" {
		t.Errorf("expected safe detail, got %v", body["detail"])
	}
}
