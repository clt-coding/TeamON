package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestApplicationInputNormalize(t *testing.T) {
	got, err := ApplicationInput{Note: ptrTo("  Gram supportem \n")}.Normalize()
	if err != nil || got.Note == nil || *got.Note != "Gram supportem" {
		t.Errorf("Normalize() = %+v, %v; want a trimmed note", got, err)
	}

	for _, note := range []*string{nil, ptrTo(""), ptrTo("   ")} {
		got, err := ApplicationInput{Note: note}.Normalize()
		if err != nil || got.Note != nil {
			t.Errorf("Normalize(%v) = %+v, %v; want no note", note, got, err)
		}
	}

	_, err = ApplicationInput{Note: ptrTo(strings.Repeat("a", MaxApplicationNoteLength+1))}.Normalize()
	var fe *FieldError
	if !errors.As(err, &fe) || fe.Field != "note" {
		t.Errorf("too long note: error = %v, want a FieldError for note", err)
	}
}
