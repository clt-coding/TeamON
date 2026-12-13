package domain

import (
	"errors"
	"slices"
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

func TestParseApplicationStatuses(t *testing.T) {
	def := []string{"PENDING"}
	got, err := ParseApplicationStatuses([]string{" accepted", "", "PENDING", "Accepted"}, def)
	if err != nil || !slices.Equal(got, []string{"ACCEPTED", "PENDING"}) {
		t.Errorf("ParseApplicationStatuses() = %v, %v", got, err)
	}
	if got, err := ParseApplicationStatuses(nil, def); err != nil || !slices.Equal(got, def) {
		t.Errorf("no filter = %v, %v; want the default", got, err)
	}
	_, err = ParseApplicationStatuses([]string{"DONE"}, def)
	var fe *FieldError
	if !errors.As(err, &fe) || fe.Field != "status" {
		t.Errorf("unknown status: error = %v, want a FieldError for status", err)
	}
	if all := AllApplicationStatuses(); len(all) != 4 {
		t.Errorf("AllApplicationStatuses() = %v", all)
	}
}

func TestParseDecision(t *testing.T) {
	for in, want := range map[string]string{"ACCEPTED": "ACCEPTED", " rejected ": "REJECTED"} {
		if got, err := ParseDecision(in); err != nil || got != want {
			t.Errorf("ParseDecision(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "PENDING", "WITHDRAWN", "yes"} {
		_, err := ParseDecision(in)
		var fe *FieldError
		if !errors.As(err, &fe) || fe.Field != "status" {
			t.Errorf("ParseDecision(%q) error = %v, want a FieldError for status", in, err)
		}
	}
}
