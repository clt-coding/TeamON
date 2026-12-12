package domain

import (
	"encoding/base64"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func validListing() ListingInput {
	return ListingInput{
		Type:          "team",
		Title:         "  Szukamy supporta na turniej  ",
		Description:   "  Gramy w weekendy.\nBez tiltu.  ",
		Roles:         []string{"support", "", "SUPPORT", "jungle"},
		Slots:         2,
		GameModes:     []string{"flex", "ARAM", "flex"},
		MinRank:       ptr("gold"),
		MaxRank:       ptr("DIAMOND"),
		Languages:     []string{"pl", "EN"},
		Commitment:    "permanent",
		VoiceRequired: true,
	}
}

func TestListingInputNormalize(t *testing.T) {
	got, err := validListing().Normalize()
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	want := ListingInput{
		Type:          "TEAM",
		Title:         "Szukamy supporta na turniej",
		Description:   "Gramy w weekendy.\nBez tiltu.",
		Roles:         []string{"SUPPORT", "JUNGLE"},
		Slots:         2,
		GameModes:     []string{"FLEX", "ARAM"},
		MinRank:       ptr("GOLD"),
		MaxRank:       ptr("DIAMOND"),
		Languages:     []string{"PL", "EN"},
		Commitment:    "PERMANENT",
		VoiceRequired: true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Normalize() =\n%+v\nwant\n%+v", got, want)
	}
}

func TestListingInputNormalizeDefaults(t *testing.T) {
	got, err := ListingInput{Title: "Duo na wieczór", Roles: []string{"MID"}, Commitment: "ONE_DAY", MinRank: ptr(" ")}.Normalize()
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	want := ListingInput{
		Type: "DUO", Title: "Duo na wieczór", Description: "", Roles: []string{"MID"}, Slots: 1,
		GameModes: []string{}, Languages: []string{}, Commitment: "ONE_DAY",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Normalize() = %+v, want %+v", got, want)
	}
}

func TestListingInputNormalizeInvalid(t *testing.T) {
	with := func(change func(*ListingInput)) ListingInput {
		in := validListing()
		change(&in)
		return in
	}
	tests := []struct {
		name  string
		in    ListingInput
		field string
	}{
		{"unknown type", with(func(in *ListingInput) { in.Type = "SOLO" }), "type"},
		{"no title", with(func(in *ListingInput) { in.Title = "   " }), "title"},
		{"title too short", with(func(in *ListingInput) { in.Title = "ab" }), "title"},
		{"title too long", with(func(in *ListingInput) { in.Title = strings.Repeat("a", 121) }), "title"},
		{"title on two lines", with(func(in *ListingInput) { in.Title = "duo\nna wieczór" }), "title"},
		{"description too long", with(func(in *ListingInput) { in.Description = strings.Repeat("a", 2001) }), "description"},
		{"description with NUL", with(func(in *ListingInput) { in.Description = "a\x00b" }), "description"},
		{"no roles", with(func(in *ListingInput) { in.Roles = []string{" "} }), "roles"},
		{"unknown role", with(func(in *ListingInput) { in.Roles = []string{"FILL"} }), "roles"},
		{"unknown game mode", with(func(in *ListingInput) { in.GameModes = []string{"URF"} }), "gameModes"},
		{"unknown min rank", with(func(in *ListingInput) { in.MinRank = ptr("WOOD") }), "minRank"},
		{"unknown max rank", with(func(in *ListingInput) { in.MaxRank = ptr("WOOD") }), "maxRank"},
		{"min rank above max rank", with(func(in *ListingInput) { in.MinRank, in.MaxRank = ptr("MASTER"), ptr("GOLD") }), "maxRank"},
		{"invalid language", with(func(in *ListingInput) { in.Languages = []string{"POL"} }), "languages"},
		{"no commitment", with(func(in *ListingInput) { in.Commitment = "" }), "commitment"},
		{"unknown commitment", with(func(in *ListingInput) { in.Commitment = "FOREVER" }), "commitment"},
		{"5 slots", with(func(in *ListingInput) { in.Slots = 5 }), "slots"},
		{"negative slots", with(func(in *ListingInput) { in.Slots = -1 }), "slots"},
		{"duo for 2 players", with(func(in *ListingInput) { in.Type, in.Slots = "DUO", 2 }), "slots"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.in.Normalize()
			var fe *FieldError
			if !errors.As(err, &fe) || fe.Field != tt.field || fe.Message == "" {
				t.Fatalf("Normalize() = %+v, %v; want a FieldError for %q", got, err, tt.field)
			}
			if !reflect.DeepEqual(got, ListingInput{}) {
				t.Errorf("Normalize() returned %+v with an error", got)
			}
		})
	}
}

func TestIsUUID(t *testing.T) {
	if !IsUUID("8b6f0d2e-0000-4000-8000-00000000ABCD") {
		t.Error("a UUID was rejected")
	}
	for _, s := range []string{"", "123", "8b6f0d2e-0000-4000-8000-00000000abcg", "8b6f0d2e00004000800000000000abcd", " 8b6f0d2e-0000-4000-8000-00000000abcd"} {
		if IsUUID(s) {
			t.Errorf("IsUUID(%q) = true", s)
		}
	}
}

func TestListingQueryParseDefaults(t *testing.T) {
	got, err := ListingQuery{}.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	want := ListingFilter{
		GameModes: []string{}, Roles: []string{}, Champions: []string{},
		Statuses: []string{"ACTIVE"}, Limit: DefaultListingPageSize,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse() = %+v, want %+v", got, want)
	}
}

func TestListingQueryParse(t *testing.T) {
	cursor := ListingCursor{CreatedAt: time.Date(2026, 12, 9, 14, 0, 0, 123456000, time.UTC), ID: "8b6f0d2e-0000-4000-8000-000000000001"}
	got, err := ListingQuery{
		Type: "tournament", GameModes: []string{"flex", "SOLO_DUO"}, Roles: []string{"mid"},
		MinRank: "gold", MaxRank: "gold", Language: "pl", VoiceRequired: " TRUE ",
		Champions: []string{"Lux", "lux"}, Query: "  wieczorem ", Author: " Nyxie ",
		Status: []string{"closed", "ACTIVE"}, Sort: "oldest", Limit: "50", Cursor: cursor.Encode(),
	}.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	want := ListingFilter{
		Type: "TOURNAMENT", GameModes: []string{"FLEX", "SOLO_DUO"}, Roles: []string{"MID"},
		MinRank: "GOLD", MaxRank: "GOLD", Language: "PL", VoiceRequired: ptr(true),
		Champions: []string{"Lux"}, Query: "wieczorem", Author: "Nyxie",
		Statuses: []string{"CLOSED", "ACTIVE"}, Oldest: true, Limit: 50, After: &cursor,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Parse() =\n%+v\nwant\n%+v", got, want)
	}

	got, err = ListingQuery{VoiceRequired: "false", Sort: "NEWEST"}.Parse()
	if err != nil || got.VoiceRequired == nil || *got.VoiceRequired || got.Oldest {
		t.Errorf("voiceRequired=false, sort=newest: %+v, %v", got, err)
	}
}

func TestListingQueryParseInvalid(t *testing.T) {
	b64 := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	tests := []struct {
		name  string
		q     ListingQuery
		field string
	}{
		{"type", ListingQuery{Type: "SOLO"}, "type"},
		{"game mode", ListingQuery{GameModes: []string{"URF"}}, "gameModes"},
		{"role", ListingQuery{Roles: []string{"FILL"}}, "roles"},
		{"min rank", ListingQuery{MinRank: "WOOD"}, "minRank"},
		{"max rank", ListingQuery{MaxRank: "WOOD"}, "maxRank"},
		{"rank order", ListingQuery{MinRank: "DIAMOND", MaxRank: "IRON"}, "maxRank"},
		{"language", ListingQuery{Language: "polski"}, "language"},
		{"too many champions", ListingQuery{Champions: strings.Split("a,b,c,d,e,f,g,h,i,j,k", ",")}, "champions"},
		{"query too long", ListingQuery{Query: strings.Repeat("q", 101)}, "q"},
		{"status", ListingQuery{Status: []string{"DELETED"}}, "status"},
		{"sort", ListingQuery{Sort: "random"}, "sort"},
		{"author", ListingQuery{Author: "no spaces"}, "author"},
		{"voice", ListingQuery{VoiceRequired: "yes"}, "voiceRequired"},
		{"limit not a number", ListingQuery{Limit: "ten"}, "limit"},
		{"limit 0", ListingQuery{Limit: "0"}, "limit"},
		{"limit 51", ListingQuery{Limit: "51"}, "limit"},
		{"cursor not base64", ListingQuery{Cursor: "%%%"}, "cursor"},
		{"cursor without id", ListingQuery{Cursor: b64("2026-12-09T14:00:00Z")}, "cursor"},
		{"cursor bad time", ListingQuery{Cursor: b64("yesterday|8b6f0d2e-0000-4000-8000-000000000001")}, "cursor"},
		{"cursor bad id", ListingQuery{Cursor: b64("2026-12-09T14:00:00Z|1")}, "cursor"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.q.Parse()
			var fe *FieldError
			if !errors.As(err, &fe) || fe.Field != tt.field {
				t.Fatalf("Parse() = %+v, %v; want a FieldError for %q", got, err, tt.field)
			}
		})
	}
}

// savedListing is a listing as the database returns it (already normalized).
func savedListing() *Listing {
	return &Listing{
		ID: "8b6f0d2e-0000-4000-8000-000000000001", Type: "TEAM", Title: "Szukamy junglera",
		Description: "Gramy wieczorami", Roles: []string{"JUNGLE"}, Slots: 2, GameModes: []string{"FLEX"},
		MinRank: ptr("SILVER"), MaxRank: ptr("GOLD"), Languages: []string{"PL"}, Commitment: "PERMANENT",
		VoiceRequired: true, Status: ListingActive, Author: Profile{UserID: "u1"},
	}
}

// savedInput is savedListing's editable fields.
func savedInput() ListingInput {
	return ListingInput{
		Type: "TEAM", Title: "Szukamy junglera", Description: "Gramy wieczorami", Roles: []string{"JUNGLE"},
		Slots: 2, GameModes: []string{"FLEX"}, MinRank: ptr("SILVER"), MaxRank: ptr("GOLD"),
		Languages: []string{"PL"}, Commitment: "PERMANENT", VoiceRequired: true,
	}
}

func TestListingPatchIsEmpty(t *testing.T) {
	if !(ListingPatch{}).IsEmpty() {
		t.Error("an empty patch is not empty")
	}
	// A field set to its zero value is still a change.
	for name, p := range map[string]ListingPatch{
		"voiceRequired false": {VoiceRequired: Optional[bool]{Set: true}},
		"maxRank null":        {MaxRank: Optional[*string]{Set: true}},
		"empty description":   {Description: Optional[string]{Set: true}},
	} {
		if p.IsEmpty() {
			t.Errorf("%s: IsEmpty() = true", name)
		}
	}
}

func TestListingPatchApplyToKeepsOmittedFields(t *testing.T) {
	l := savedListing()
	got, err := ListingPatch{}.ApplyTo(l)
	if err != nil || !reflect.DeepEqual(got, savedInput()) {
		t.Errorf("ApplyTo({}) = %+v, %v; want %+v", got, err, savedInput())
	}
	if !reflect.DeepEqual(l, savedListing()) {
		t.Errorf("ApplyTo changed the listing: %+v", l)
	}
}

func TestListingPatchApplyTo(t *testing.T) {
	tests := []struct {
		name   string
		p      ListingPatch
		change func(*ListingInput) // what changes in savedInput
	}{
		{"title, cleaned",
			ListingPatch{Title: Optional[string]{Set: true, Value: "  Nowy tytuł "}},
			func(in *ListingInput) { in.Title = "Nowy tytuł" }},
		{"empty description",
			ListingPatch{Description: Optional[string]{Set: true, Value: ""}},
			func(in *ListingInput) { in.Description = "" }},
		{"roles, uppercased without duplicates",
			ListingPatch{Roles: Optional[[]string]{Set: true, Value: []string{"mid", "top", "MID"}}},
			func(in *ListingInput) { in.Roles = []string{"MID", "TOP"} }},
		{"no game modes",
			ListingPatch{GameModes: Optional[[]string]{Set: true, Value: []string{}}},
			func(in *ListingInput) { in.GameModes = nil }},
		{"maxRank null removes the limit",
			ListingPatch{MaxRank: Optional[*string]{Set: true}},
			func(in *ListingInput) { in.MaxRank = nil }},
		{"voiceRequired false",
			ListingPatch{VoiceRequired: Optional[bool]{Set: true, Value: false}},
			func(in *ListingInput) { in.VoiceRequired = false }},
		{"DUO with 1 slot in the same patch",
			ListingPatch{Type: Optional[string]{Set: true, Value: "duo"}, Slots: Optional[int]{Set: true, Value: 1}},
			func(in *ListingInput) { in.Type, in.Slots = "DUO", 1 }},
		{"several fields",
			ListingPatch{
				Slots:      Optional[int]{Set: true, Value: 4},
				Commitment: Optional[string]{Set: true, Value: "one_day"},
				Languages:  Optional[[]string]{Set: true, Value: []string{"en"}},
			},
			func(in *ListingInput) { in.Slots, in.Commitment, in.Languages = 4, "ONE_DAY", []string{"EN"} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := savedInput()
			tt.change(&want)
			want, err := want.Normalize() // the same cleaning as a full save
			if err != nil {
				t.Fatalf("test data: %v", err)
			}
			got, err := tt.p.ApplyTo(savedListing())
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("ApplyTo() = %+v, %v\nwant %+v", got, err, want)
			}
		})
	}
}

func TestListingPatchApplyToInvalid(t *testing.T) {
	tests := []struct {
		name  string
		p     ListingPatch
		field string
	}{
		{"title too short", ListingPatch{Title: Optional[string]{Set: true, Value: " ab "}}, "title"},
		{"empty title", ListingPatch{Title: Optional[string]{Set: true}}, "title"},
		{"no roles", ListingPatch{Roles: Optional[[]string]{Set: true, Value: []string{}}}, "roles"},
		{"unknown game mode", ListingPatch{GameModes: Optional[[]string]{Set: true, Value: []string{"URF"}}}, "gameModes"},
		{"0 slots", ListingPatch{Slots: Optional[int]{Set: true}}, "slots"},
		{"5 slots", ListingPatch{Slots: Optional[int]{Set: true, Value: 5}}, "slots"},
		{"no commitment", ListingPatch{Commitment: Optional[string]{Set: true}}, "commitment"},
		// The checks see the fields that stay: 2 slots, maxRank GOLD.
		{"DUO with the old 2 slots", ListingPatch{Type: Optional[string]{Set: true, Value: "DUO"}}, "slots"},
		{"minRank above the old maxRank", ListingPatch{MinRank: Optional[*string]{Set: true, Value: ptr("MASTER")}}, "maxRank"},
		{"maxRank below the old minRank", ListingPatch{MaxRank: Optional[*string]{Set: true, Value: ptr("IRON")}}, "maxRank"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.p.ApplyTo(savedListing())
			var fe *FieldError
			if !errors.As(err, &fe) || fe.Field != tt.field || fe.Message == "" {
				t.Fatalf("ApplyTo() = %+v, %v; want a FieldError for %q", got, err, tt.field)
			}
			if !reflect.DeepEqual(got, ListingInput{}) {
				t.Errorf("ApplyTo() returned %+v with an error", got)
			}
		})
	}
}
