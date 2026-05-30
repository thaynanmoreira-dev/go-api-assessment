package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"mundoinvest/internal/domain/apperr"
)

// statusForError must map each domain sentinel (and wrapped variants) to the
// HTTP status codes defined in SPEC §8, defaulting to 500 for unknown errors.
func TestStatusForError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"validation", apperr.ErrValidation, http.StatusBadRequest},
		{"validation wrapped", fmt.Errorf("%w: bad email", apperr.ErrValidation), http.StatusBadRequest},
		{"not found", apperr.ErrNotFound, http.StatusNotFound},
		{"not found wrapped", fmt.Errorf("%w: client x", apperr.ErrNotFound), http.StatusNotFound},
		{"conflict", apperr.ErrConflict, http.StatusConflict},
		{"conflict wrapped", fmt.Errorf("%w: event x", apperr.ErrConflict), http.StatusConflict},
		{"unknown maps to 500", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statusForError(tt.err); got != tt.want {
				t.Errorf("statusForError(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
}
