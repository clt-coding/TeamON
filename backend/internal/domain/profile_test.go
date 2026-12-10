package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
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
		Age:               ptr(21),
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
		Age:               ptr(21),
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
	*in.Age = 99
	if *got.Age != 21 {
		t.Error("Normalize() kept a pointer to the input")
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
		{"age 12", ProfileInput{Age: ptr(12)}, "age"},
		{"age 101", ProfileInput{Age: ptr(101)}, "age"},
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
	_, err := ProfileInput{DiscordTag: ptr("a"), Age: ptr(5), Interests: []string{strings.Repeat("x", 40)}}.Normalize()

	var fe *FieldError
	if !errors.As(err, &fe) || fe.Field != "discord" {
		t.Fatalf("error = %v, want the discord field", err)
	}
	if fe.Error() != "discord: must be 2-64 characters long" {
		t.Errorf("Error() = %q", fe.Error())
	}
}
