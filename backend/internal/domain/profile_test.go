package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func TestProfileInputNormalize(t *testing.T) {
	in := ProfileInput{
		DiscordTag:        ptr("  nyxie  "),
		RiotID:            ptr(" Nyx Lux #EUW1 "),
		CountryCode:       ptr(" pl "),
		RankTier:          ptr("gold"),
		RankDivision:      ptr(2),
		Positions:         []string{"mid", " TOP ", "", "MID"},
		Languages:         []string{"pl", "EN", " ", "PL"},
		Gender:            "female",
		BirthDate:         ptr(" 2005-03-14 "),
		YearsPlaying:      ptr(0),
		VoiceChatPref:     "voice",
		PlayStyle:         "ranked_duo",
		LookingNow:        true,
		Bio:               ptr("  Hej!\nGram wieczorami.\t:)  "),
		FavoriteChampions: []string{" Lux ", "lux", "", "Kai'Sa"},
		Interests:         []string{"Anime", "ANIME", "Kawa"},
	}

	got, err := in.Normalize()
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	want := ProfileInput{
		DiscordTag:        ptr("nyxie"),
		RiotID:            ptr("Nyx Lux#EUW1"),
		CountryCode:       ptr("PL"),
		RankTier:          ptr("GOLD"),
		RankDivision:      ptr(2),
		Positions:         []string{"MID", "TOP"},
		Languages:         []string{"PL", "EN"},
		Gender:            "FEMALE",
		BirthDate:         ptr("2005-03-14"),
		YearsPlaying:      ptr(0),
		VoiceChatPref:     "VOICE",
		PlayStyle:         "RANKED_DUO",
		LookingNow:        true,
		Bio:               ptr("Hej!\nGram wieczorami.\t:)"),
		FavoriteChampions: []string{"Lux", "Kai'Sa"},
		Interests:         []string{"Anime", "Kawa"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Normalize() =\n%+v\nwant\n%+v", got, want)
	}
	// The result doesn't share pointers with the input.
	*in.YearsPlaying = 9
	if *got.YearsPlaying != 0 {
		t.Error("Normalize() kept a pointer to the input")
	}
}

// yearsAgo is today's date n years ago: someone born then is n years old.
func yearsAgo(n int) string {
	return time.Now().UTC().AddDate(-n, 0, 0).Format(time.DateOnly)
}

func TestValidatorBirthDate(t *testing.T) {
	today := time.Date(2026, 12, 22, 15, 30, 0, 0, time.UTC)
	tests := []struct {
		name, date string
		now        time.Time
		ok         bool
	}{
		{"13th birthday", "2013-12-22", today, true},
		{"a day before the 13th birthday", "2013-12-23", today, false},
		{"100 years, last day", "1925-12-23", today, true},
		{"101st birthday", "1925-12-22", today, false},
		{"tomorrow", "2026-12-23", today, false},
		{"born on Feb 29, 13 on Mar 1", "2012-02-29", time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC), true},
		{"born on Feb 29, still 12 on Feb 28", "2012-02-29", time.Date(2025, 2, 28, 23, 59, 0, 0, time.UTC), false},
		{"no such day", "2005-02-30", today, false},
		{"no leading zeros", "2005-3-4", today, false},
		{"with a time", "2005-03-14T00:00:00Z", today, false},
		{"not a date", "abc", today, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v validator
			got := v.birthDate(&tt.date, tt.now)
			if tt.ok {
				if v.err != nil || got == nil || *got != tt.date {
					t.Errorf("birthDate(%q) = %v, %v; want it accepted", tt.date, got, v.err)
				}
				return
			}
			if got != nil || v.err == nil || v.err.Field != "birthDate" || v.err.Message == "" {
				t.Errorf("birthDate(%q) = %v, %+v; want a birthDate error", tt.date, got, v.err)
			}
		})
	}
}

func TestValidateBirthDate(t *testing.T) {
	for _, empty := range []*string{nil, ptr(" ")} {
		if got, err := ValidateBirthDate(empty); got != nil || err != nil {
			t.Errorf("no date: %v, %v; want nil, nil", got, err)
		}
	}
	if got, err := ValidateBirthDate(ptr(" 2005-03-14 ")); err != nil || got == nil || *got != "2005-03-14" {
		t.Errorf("valid date: %v, %v", got, err)
	}
	var fe *FieldError
	if got, err := ValidateBirthDate(ptr(yearsAgo(12))); got != nil || !errors.As(err, &fe) || fe.Field != "birthDate" {
		t.Errorf("12 years old: %v, %v; want a FieldError for birthDate", got, err)
	}
}

func TestProfileInputNormalizeEmpty(t *testing.T) {
	blank := ptr("   ")
	for name, in := range map[string]ProfileInput{
		"zero":   {},
		"blanks": {DiscordTag: blank, RiotID: blank, CountryCode: blank, RankTier: blank, Bio: blank, Gender: " "},
	} {
		got, err := in.Normalize()
		if err != nil {
			t.Fatalf("%s: Normalize() error = %v", name, err)
		}
		want := ProfileInput{
			Positions:         []string{},
			Languages:         []string{},
			Gender:            "UNSPECIFIED",
			VoiceChatPref:     "ANY",
			PlayStyle:         "CASUAL",
			FavoriteChampions: []string{},
			Interests:         []string{},
		}
		// Lists must be [] (never nil): the columns are NOT NULL.
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: Normalize() = %+v, want %+v", name, got, want)
		}
	}
}

func TestProfileInputNormalizeDropsMeaninglessDivision(t *testing.T) {
	for _, tier := range []*string{nil, ptr(""), ptr("MASTER"), ptr("challenger")} {
		got, err := ProfileInput{RankTier: tier, RankDivision: ptr(3)}.Normalize()
		if err != nil || got.RankDivision != nil {
			t.Errorf("rank %v: division = %v, err = %v; want no division", tier, got.RankDivision, err)
		}
	}
}

func TestProfileInputNormalizeInvalid(t *testing.T) {
	many := func(n int, item func(i int) string) []string {
		list := make([]string, n)
		for i := range list {
			list[i] = item(i)
		}
		return list
	}
	languages := []string{"PL", "EN", "DE", "FR", "ES", "IT", "PT", "NL", "CS", "SK", "UK"}

	tests := []struct {
		name  string
		in    ProfileInput
		field string
	}{
		{"discord too short", ProfileInput{DiscordTag: ptr("a")}, "discord"},
		{"discord too long", ProfileInput{DiscordTag: ptr(strings.Repeat("a", 65))}, "discord"},
		{"discord with a line break", ProfileInput{DiscordTag: ptr("ny\nxie")}, "discord"},
		{"riot id without a tag", ProfileInput{RiotID: ptr("Nyx")}, "riotId"},
		{"riot id name too short", ProfileInput{RiotID: ptr("Ny#EUW")}, "riotId"},
		{"riot id name too long", ProfileInput{RiotID: ptr(strings.Repeat("n", 17) + "#EUW")}, "riotId"},
		{"riot id tag too short", ProfileInput{RiotID: ptr("Nyx#EU")}, "riotId"},
		{"riot id tag with a dash", ProfileInput{RiotID: ptr("Nyx#EU-W")}, "riotId"},
		{"riot id with NUL", ProfileInput{RiotID: ptr("Ny\x00x#EUW")}, "riotId"},
		{"country of three letters", ProfileInput{CountryCode: ptr("POL")}, "countryCode"},
		{"country with a digit", ProfileInput{CountryCode: ptr("P1")}, "countryCode"},
		{"unknown rank", ProfileInput{RankTier: ptr("WOOD"), RankDivision: ptr(1)}, "rank"},
		{"rank without division", ProfileInput{RankTier: ptr("GOLD")}, "rankDivision"},
		{"division 0", ProfileInput{RankTier: ptr("GOLD"), RankDivision: ptr(0)}, "rankDivision"},
		{"division 5", ProfileInput{RankTier: ptr("IRON"), RankDivision: ptr(5)}, "rankDivision"},
		{"unknown position", ProfileInput{Positions: []string{"MID", "FILL"}}, "positions"},
		{"language of three letters", ProfileInput{Languages: []string{"PL", "ENG"}}, "languages"},
		{"too many languages", ProfileInput{Languages: languages}, "languages"},
		{"unknown gender", ProfileInput{Gender: "X"}, "gender"},
		{"birth date of a 12-year-old", ProfileInput{BirthDate: ptr(yearsAgo(12))}, "birthDate"},
		{"birth date in another format", ProfileInput{BirthDate: ptr("14.03.2005")}, "birthDate"},
		{"negative years playing", ProfileInput{YearsPlaying: ptr(-1)}, "yearsPlaying"},
		{"31 years playing", ProfileInput{YearsPlaying: ptr(31)}, "yearsPlaying"},
		{"unknown voice chat", ProfileInput{VoiceChatPref: "DISCORD"}, "voiceChat"},
		{"unknown play style", ProfileInput{PlayStyle: "CHILL"}, "playStyle"},
		{"bio too long", ProfileInput{Bio: ptr(strings.Repeat("ż", MaxBioLength+1))}, "bio"},
		{"bio with NUL", ProfileInput{Bio: ptr("hej\x00")}, "bio"},
		{"too many champions", ProfileInput{FavoriteChampions: many(6, func(i int) string { return string(rune('A'+i)) + "hri" })}, "favoriteChampions"},
		{"champion name too long", ProfileInput{FavoriteChampions: []string{strings.Repeat("a", MaxTagLength+1)}}, "favoriteChampions"},
		{"too many interests", ProfileInput{Interests: many(11, func(i int) string { return string(rune('a' + i)) })}, "interests"},
		{"interest with a line break", ProfileInput{Interests: []string{"kawa\nherbata"}}, "interests"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.in.Normalize()
			var fe *FieldError
			if !errors.As(err, &fe) {
				t.Fatalf("Normalize() = %+v, %v; want a *FieldError", got, err)
			}
			if fe.Field != tt.field || fe.Message == "" {
				t.Errorf("error = %+v, want field %q with a message", fe, tt.field)
			}
			if !reflect.DeepEqual(got, ProfileInput{}) {
				t.Errorf("Normalize() returned %+v with an error, want the zero value", got)
			}
		})
	}
}

func TestProfileInputNormalizeReportsTheFirstField(t *testing.T) {
	_, err := ProfileInput{DiscordTag: ptr("a"), BirthDate: ptr("x"), Interests: []string{strings.Repeat("x", 40)}}.Normalize()

	var fe *FieldError
	if !errors.As(err, &fe) || fe.Field != "discord" {
		t.Fatalf("error = %v, want the discord field", err)
	}
	if fe.Error() != "discord: must be 2-64 characters long" {
		t.Errorf("Error() = %q", fe.Error())
	}
}
