package domain

import "time"

// Application is a player applying to a listing (applications). The
// captain answers it later; until then it is PENDING.
type Application struct {
	ID          string
	ListingID   string
	ApplicantID string
	Note        *string // optional message to the captain
	Status      string
	RespondedAt *time.Time // when it left PENDING (answered or withdrawn)
	CreatedAt   time.Time
}

const (
	ApplicationPending   = "PENDING"
	ApplicationWithdrawn = "WITHDRAWN"

	MaxApplicationNoteLength = 500 // applications_note_length in the database
)

// ApplicationInput is what the applicant writes.
type ApplicationInput struct {
	Note *string
}

// Normalize trims the note ("" → nil) and checks its length. The error is a
// *FieldError.
func (in ApplicationInput) Normalize() (ApplicationInput, error) {
	var v validator
	out := ApplicationInput{Note: v.text("note", in.Note, 1, MaxApplicationNoteLength, true)}
	if v.err != nil {
		return ApplicationInput{}, v.err
	}
	return out, nil
}
