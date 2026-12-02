package cards

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
)

// fieldError validates one card and returns the first field error of its invalid_card error.
func fieldError(t *testing.T, c Card) kernel.FieldError {
	t.Helper()
	_, err := Validate([]Card{c})
	var ke *kernel.Error
	if !errors.As(err, &ke) || ke.Code != "invalid_card" || len(ke.Fields) == 0 {
		t.Fatalf("want invalid_card, got %v", err)
	}
	return ke.Fields[0]
}

func card(typ, data string) Card { return Card{Type: typ, Version: 1, Data: json.RawMessage(data)} }
