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

	// Set only by the lists: the listing for its applicant, the applicant's
	// public profile (never the Discord tag) for the captain.
	Listing   *Listing
	Applicant *Profile
}

const (
	ApplicationPending   = "PENDING"
	ApplicationAccepted  = "ACCEPTED"
	ApplicationRejected  = "REJECTED"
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

// Values of the application_status enum.
var applicationStatuses = []string{ApplicationPending, ApplicationAccepted, ApplicationRejected, ApplicationWithdrawn}

// AllApplicationStatuses returns every status, e.g. as a default filter.
func AllApplicationStatuses() []string {
	return append([]string(nil), applicationStatuses...)
}

// ParseApplicationStatuses checks the "status" query parameter (blank
// entries skipped, any case, no duplicates). An empty list gives def. The
// error is a *FieldError for "status".
func ParseApplicationStatuses(list, def []string) ([]string, error) {
	var v validator
	out := v.enumList("status", list, applicationStatuses)
	if v.err != nil {
		return nil, v.err
	}
	if len(out) == 0 {
		return def, nil
	}
	return out, nil
}

// ParseDecision checks the captain's answer: ACCEPTED or REJECTED, in any
// case. The error is a *FieldError for "status".
func ParseDecision(status string) (string, error) {
	var v validator
	d := v.enum("status", status, []string{ApplicationAccepted, ApplicationRejected}, "")
	if d == "" {
		v.fail("status", "must be ACCEPTED or REJECTED")
	}
	if v.err != nil {
		return "", v.err
	}
	return d, nil
}

// Contact is the other side of an accepted application: the captain sees
// the applicant's, the applicant the captain's. Discord is nil if they
// haven't saved one.
type Contact struct {
	UserID   string
	Username *string
	Discord  *string
}
