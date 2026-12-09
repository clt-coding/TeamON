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
