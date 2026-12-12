package domain

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Listing is a post like "looking for a duo for tonight" (listings). Author
// is the captain's public profile: it never has the Discord tag.
type Listing struct {
	ID            string
	Type          string
	Title         string
	Description   string
	Roles         []string // roles the captain is looking for
	Slots         int      // how many players
	GameModes     []string
	MinRank       *string // nil: no limit
	MaxRank       *string
	Languages     []string // required languages
	Commitment    string
	VoiceRequired bool
	Status        string
	ClosedAt      *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Author        Profile
}

const (
	ListingActive = "ACTIVE"
	ListingClosed = "CLOSED"

	MinListingTitleLength       = 3
	MaxListingTitleLength       = 120
	MaxListingDescriptionLength = 2000
	MaxListingSlots             = 4
	// The database enforces it too (check_listing_captain).
	MaxActiveListings = 5

	DefaultListingPageSize = 20
	MaxListingPageSize     = 50
	MaxSearchLength        = 100
	MaxChampionFilters     = 10
)

// Values of the database enums.
var (
	listingTypes    = []string{"DUO", "TEAM", "TOURNAMENT"}
	gameModes       = []string{"SOLO_DUO", "FLEX", "RANKED_5V5", "DRAFT", "ARAM", "ARENA", "CLASSIC"}
	commitments     = []string{"ONE_DAY", "PERMANENT"}
	listingStatuses = []string{ListingActive, ListingClosed}
	listingSorts    = []string{"NEWEST", "OLDEST"}
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsUUID reports whether s looks like a UUID, so an id from a URL can be
// rejected before it reaches the database.
func IsUUID(s string) bool {
	return uuidPattern.MatchString(s)
}

// ListingInput is what the author writes. Saving replaces every field.
type ListingInput struct {
	Type          string
	Title         string
	Description   string
	Roles         []string
	Slots         int
	GameModes     []string
	MinRank       *string
	MaxRank       *string
	Languages     []string
	Commitment    string
	VoiceRequired bool
}

// Normalize checks a listing against the rules of the database and cleans it
// like ProfileInput.Normalize: trimmed strings, uppercase enums, no
// duplicates. Defaults: type DUO, 1 slot, empty description. The error is a
// *FieldError for the first invalid field.
func (in ListingInput) Normalize() (ListingInput, error) {
	var v validator
	out := ListingInput{
		Type:          v.enum("type", in.Type, listingTypes, "DUO"),
		Title:         v.requiredText("title", in.Title, MinListingTitleLength, MaxListingTitleLength),
		Description:   deref(v.text("description", &in.Description, 1, MaxListingDescriptionLength, true)),
		Roles:         v.enumList("roles", in.Roles, positions),
		GameModes:     v.enumList("gameModes", in.GameModes, gameModes),
		MinRank:       v.optionalEnum("minRank", in.MinRank, ranks),
		MaxRank:       v.optionalEnum("maxRank", in.MaxRank, ranks),
		Languages:     v.languages(in.Languages),
		Commitment:    v.requiredEnum("commitment", in.Commitment, commitments),
		VoiceRequired: in.VoiceRequired,
	}
	if len(out.Roles) == 0 {
		v.fail("roles", "pick at least one role")
	}

	out.Slots = in.Slots
	if out.Slots == 0 {
		out.Slots = 1
	}
	switch {
	case out.Slots < 1 || out.Slots > MaxListingSlots:
		v.fail("slots", fmt.Sprintf("must be between 1 and %d", MaxListingSlots))
	case out.Type == "DUO" && out.Slots != 1:
		v.fail("slots", "a DUO listing looks for 1 player")
	}

	if out.MinRank != nil && out.MaxRank != nil && slices.Index(ranks, *out.MinRank) > slices.Index(ranks, *out.MaxRank) {
		v.fail("maxRank", "must not be lower than minRank")
	}

	if v.err != nil {
		return ListingInput{}, v.err
	}
	return out, nil
}

// requiredText is text that can't be empty.
func (v *validator) requiredText(field, s string, minLen, maxLen int) string {
	t := v.text(field, &s, minLen, maxLen, false)
	if t == nil {
		v.fail(field, fmt.Sprintf("must be %d-%d characters long", minLen, maxLen))
		return ""
	}
	return *t
}

// requiredEnum is an enum without a default.
func (v *validator) requiredEnum(field, s string, allowed []string) string {
	value := v.enum(field, s, allowed, "")
	if value == "" {
		v.fail(field, "must be one of "+strings.Join(allowed, ", "))
	}
	return value
}

// optionalEnum is an enum where nil or "" means "not set".
func (v *validator) optionalEnum(field string, s *string, allowed []string) *string {
	value := v.enum(field, deref(s), allowed, "")
	if value == "" {
		return nil
	}
	return &value
}

// ListingQuery is the raw query string of a listing search (GET /listings):
// lists may be given as "a,b" or as repeated parameters.
type ListingQuery struct {
	Type          string
	GameModes     []string
	Roles         []string
	MinRank       string
	MaxRank       string
	Language      string
	VoiceRequired string
	Champions     []string
	Query         string
	Author        string
	Status        []string
	Sort          string
	Limit         string
	Cursor        string
}

// ListingFilter is a checked ListingQuery.
type ListingFilter struct {
	Type          string
	GameModes     []string // listings with any of them
	Roles         []string // listings looking for any of them
	MinRank       string   // the author's rank, inclusive; "" = no limit
	MaxRank       string
	Language      string // spoken by the author or required by the listing
	VoiceRequired *bool
	Champions     []string // the author's favorite champions, any of them
	Query         string   // words in the title, description or username
	Author        string   // username
	AuthorID      string   // set by the server for the player's own listings
	Statuses      []string
	Oldest        bool
	Limit         int
	After         *ListingCursor
}

// ListingCursor points after the last listing of a page.
type ListingCursor struct {
	CreatedAt time.Time
	ID        string
}

// Encode makes an opaque string for the "cursor" parameter.
func (c ListingCursor) Encode() string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + c.ID))
}

func parseListingCursor(s string) (*ListingCursor, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, false
	}
	at, id, ok := strings.Cut(string(raw), "|")
	t, err := time.Parse(time.RFC3339Nano, at)
	if !ok || err != nil || !IsUUID(id) {
		return nil, false
	}
	return &ListingCursor{CreatedAt: t, ID: id}, true
}

// Parse checks the query. Without a status only ACTIVE listings are
// listed. The error is a *FieldError named after the query parameter.
func (q ListingQuery) Parse() (ListingFilter, error) {
	var v validator
	f := ListingFilter{
		Type:      v.enum("type", q.Type, listingTypes, ""),
		GameModes: v.enumList("gameModes", q.GameModes, gameModes),
		Roles:     v.enumList("roles", q.Roles, positions),
		MinRank:   v.enum("minRank", q.MinRank, ranks, ""),
		MaxRank:   v.enum("maxRank", q.MaxRank, ranks, ""),
		Language:  deref(v.code("language", &q.Language, "language")),
		Champions: v.tags("champions", q.Champions, MaxChampionFilters),
		Query:     deref(v.text("q", &q.Query, 1, MaxSearchLength, false)),
		Statuses:  v.enumList("status", q.Status, listingStatuses),
		Oldest:    v.enum("sort", q.Sort, listingSorts, "NEWEST") == "OLDEST",
	}
	if len(f.Statuses) == 0 {
		f.Statuses = []string{ListingActive}
	}
	if f.MinRank != "" && f.MaxRank != "" && slices.Index(ranks, f.MinRank) > slices.Index(ranks, f.MaxRank) {
		v.fail("maxRank", "must not be lower than minRank")
	}

	if author := strings.TrimSpace(q.Author); author != "" {
		name, err := ValidateUsername(author)
		if err != nil {
			v.fail("author", "not a valid username")
		}
		f.Author = name
	}

	switch strings.ToLower(strings.TrimSpace(q.VoiceRequired)) {
	case "":
	case "true":
		f.VoiceRequired = ptrTo(true)
	case "false":
		f.VoiceRequired = ptrTo(false)
	default:
		v.fail("voiceRequired", "must be true or false")
	}

	f.Limit = DefaultListingPageSize
	if s := strings.TrimSpace(q.Limit); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > MaxListingPageSize {
			v.fail("limit", fmt.Sprintf("must be between 1 and %d", MaxListingPageSize))
		}
		f.Limit = n
	}

	if s := strings.TrimSpace(q.Cursor); s != "" {
		c, ok := parseListingCursor(s)
		if !ok {
			v.fail("cursor", "invalid cursor: use nextCursor from the previous page")
		}
		f.After = c
	}

	if v.err != nil {
		return ListingFilter{}, v.err
	}
	return f, nil
}

func ptrTo[T any](v T) *T { return &v }

// Optional is one field of a PATCH body. Set is false when the client left
// the field out, so it keeps its current value.
type Optional[T any] struct {
	Set   bool
	Value T
}

// ListingPatch is a partial update of a listing (PATCH /listings/{id}):
// only the fields that are Set change. The author, status and dates can't be
// patched.
type ListingPatch struct {
	Type          Optional[string]
	Title         Optional[string]
	Description   Optional[string]
	Roles         Optional[[]string]
	Slots         Optional[int]
	GameModes     Optional[[]string]
	MinRank       Optional[*string] // Value nil removes the limit
	MaxRank       Optional[*string]
	Languages     Optional[[]string]
	Commitment    Optional[string]
	VoiceRequired Optional[bool]
}

// IsEmpty reports whether the patch changes nothing.
func (p ListingPatch) IsEmpty() bool {
	return !p.Type.Set && !p.Title.Set && !p.Description.Set && !p.Roles.Set && !p.Slots.Set &&
		!p.GameModes.Set && !p.MinRank.Set && !p.MaxRank.Set && !p.Languages.Set &&
		!p.Commitment.Set && !p.VoiceRequired.Set
}

// ApplyTo puts the patch on top of the listing's current fields and checks
// the result with Normalize, so a changed field must also fit the ones that
// stay (e.g. a DUO listing has 1 slot). The error is a *FieldError.
func (p ListingPatch) ApplyTo(l *Listing) (ListingInput, error) {
	in := ListingInput{
		Type:          l.Type,
		Title:         l.Title,
		Description:   l.Description,
		Roles:         l.Roles,
		Slots:         l.Slots,
		GameModes:     l.GameModes,
		MinRank:       l.MinRank,
		MaxRank:       l.MaxRank,
		Languages:     l.Languages,
		Commitment:    l.Commitment,
		VoiceRequired: l.VoiceRequired,
	}
	set(&in.Type, p.Type)
	set(&in.Title, p.Title)
	set(&in.Description, p.Description)
	set(&in.Roles, p.Roles)
	set(&in.Slots, p.Slots)
	set(&in.GameModes, p.GameModes)
	set(&in.MinRank, p.MinRank)
	set(&in.MaxRank, p.MaxRank)
	set(&in.Languages, p.Languages)
	set(&in.Commitment, p.Commitment)
	set(&in.VoiceRequired, p.VoiceRequired)

	// Normalize turns 0 slots into the default 1; in a patch 0 is a mistake.
	if p.Slots.Set && p.Slots.Value < 1 {
		return ListingInput{}, &FieldError{Field: "slots", Message: fmt.Sprintf("must be between 1 and %d", MaxListingSlots)}
	}
	return in.Normalize()
}

// set overwrites *dst with the patched value, if there is one.
func set[T any](dst *T, o Optional[T]) {
	if o.Set {
		*dst = o.Value
	}
}
