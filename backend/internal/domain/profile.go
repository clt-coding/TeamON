package domain

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Profile is a player's gaming profile (player_profiles, 1:1 with users).
// DiscordTag is PRIVATE: only the owner may see it (and, later, the other
// side of an ACCEPTED application). So are BirthDate (others may see only Age)
// and Presence.Chosen (others may see only Presence.Status).
type Profile struct {
	UserID            string
	Username          *string
	DiscordTag        *string
	RiotID            *string
	CountryCode       *string
	RankTier          *string
	RankDivision      *int
	Positions         []string // ordered: the first one is the main role
	Languages         []string
	Gender            string
	BirthDate         *string // "YYYY-MM-DD"
	Age               *int    // calculated from the birth date
	YearsPlaying      *int
	VoiceChatPref     string
	PlayStyle         string
	LookingNow        bool
	Bio               *string
	FavoriteChampions []string
	Interests         []string
	AvatarID          *string // nil: no avatar
	Presence          Presence
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// Limits of the profile fields. The database checks the same ones (except
// MaxAge, MaxLanguages and MaxTagLength, which only the API enforces).
const (
	MinDiscordLength     = 2
	MaxDiscordLength     = 64
	MinAge               = 13
	MaxAge               = 100
	MaxYearsPlaying      = 30
	MaxBioLength         = 1000
	MaxLanguages         = 10
	MaxFavoriteChampions = 5
	MaxInterests         = 10
	MaxTagLength         = 32 // one favorite champion or interest
)

// Values of the database enums. ranks is in order, from the lowest.
var (
	ranks          = []string{"IRON", "BRONZE", "SILVER", "GOLD", "PLATINUM", "EMERALD", "DIAMOND", "MASTER", "GRANDMASTER", "CHALLENGER"}
	positions      = []string{"TOP", "JUNGLE", "MID", "BOT", "SUPPORT"}
	genders        = []string{"FEMALE", "MALE", "OTHER", "UNSPECIFIED"}
	voiceChatPrefs = []string{"VOICE", "TEXT_ONLY", "ANY"}
	playStyles     = []string{"TOURNAMENT", "RANKED_DUO", "TRYHARD", "CASUAL"}
)

var (
	// Same rule as player_profiles_riot_id_format: name 3-16 characters, tag
	// 3-5 letters or digits.
	riotIDPattern = regexp.MustCompile(`^[^#]{3,16}#[A-Za-z0-9]{3,5}$`)
	// ISO 3166-1 / ISO 639-1 code, uppercase ("PL").
	twoLetterCode = regexp.MustCompile(`^[A-Z]{2}$`)
)

// ProfileInput is what a player can edit. Saving replaces the whole profile:
// a nil or empty field is stored as empty, or as its default.
type ProfileInput struct {
	DiscordTag        *string
	RiotID            *string
	CountryCode       *string
	RankTier          *string
	RankDivision      *int
	Positions         []string
	Languages         []string
	Gender            string
	BirthDate         *string // "YYYY-MM-DD"
	YearsPlaying      *int
	VoiceChatPref     string
	PlayStyle         string
	LookingNow        bool
	Bio               *string
	FavoriteChampions []string
	Interests         []string
}

// Normalize checks the input against the rules of the database and returns a
// cleaned copy:
//   - strings are trimmed, and an empty one becomes nil;
//   - codes and enums are uppercased; an empty enum gets its default
//     (gender UNSPECIFIED, voice chat ANY, play style CASUAL);
//   - lists are never nil and lose duplicates (the first one stays);
//   - the division is dropped when it means nothing (no rank, MASTER+).
//
// The error is a *FieldError for the first invalid field.
func (in ProfileInput) Normalize() (ProfileInput, error) {
	var v validator
	out := ProfileInput{
		DiscordTag:        v.text("discord", in.DiscordTag, MinDiscordLength, MaxDiscordLength, false),
		RiotID:            v.riotID(in.RiotID),
		CountryCode:       v.code("countryCode", in.CountryCode, "country"),
		Positions:         v.enumList("positions", in.Positions, positions),
		Languages:         v.languages(in.Languages),
		Gender:            v.enum("gender", in.Gender, genders, "UNSPECIFIED"),
		BirthDate:         v.birthDate(in.BirthDate, time.Now().UTC()),
		YearsPlaying:      v.number("yearsPlaying", in.YearsPlaying, 0, MaxYearsPlaying),
		VoiceChatPref:     v.enum("voiceChat", in.VoiceChatPref, voiceChatPrefs, "ANY"),
		PlayStyle:         v.enum("playStyle", in.PlayStyle, playStyles, "CASUAL"),
		LookingNow:        in.LookingNow,
		Bio:               v.text("bio", in.Bio, 1, MaxBioLength, true),
		FavoriteChampions: v.tags("favoriteChampions", in.FavoriteChampions, MaxFavoriteChampions),
		Interests:         v.tags("interests", in.Interests, MaxInterests),
	}
	out.RankTier, out.RankDivision = v.rank(in.RankTier, in.RankDivision)

	if v.err != nil {
		return ProfileInput{}, v.err
	}
	return out, nil
}

// validator keeps the first error; later checks still run but don't replace it.
type validator struct {
	err *FieldError
}

func (v *validator) fail(field, message string) {
	if v.err == nil {
		v.err = &FieldError{Field: field, Message: message}
	}
}

// text trims an optional string ("" → nil) and checks its length in
// characters. Control characters are refused (PostgreSQL can't store NUL);
// a multiline text may contain line breaks and tabs.
func (v *validator) text(field string, s *string, minLen, maxLen int, multiline bool) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	if n := utf8.RuneCountInString(t); n < minLen || n > maxLen {
		if minLen <= 1 {
			v.fail(field, fmt.Sprintf("must be at most %d characters long", maxLen))
		} else {
			v.fail(field, fmt.Sprintf("must be %d-%d characters long", minLen, maxLen))
		}
		return nil
	}
	if hasControl(t, multiline) {
		v.fail(field, "must not contain control characters or line breaks")
		return nil
	}
	return &t
}

func hasControl(s string, allowLineBreaks bool) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		if allowLineBreaks && (r == '\n' || r == '\r' || r == '\t') {
			return false
		}
		return unicode.IsControl(r)
	})
}

// riotID checks "GameName#TAG". Spaces around the name and the tag are removed.
func (v *validator) riotID(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	name, tag, ok := strings.Cut(t, "#")
	id := strings.TrimSpace(name) + "#" + strings.TrimSpace(tag)
	if !ok || hasControl(id, false) || !riotIDPattern.MatchString(id) {
		v.fail("riotId", `must look like "Name#TAG": a name of 3-16 characters and a tag of 3-5 letters or digits`)
		return nil
	}
	return &id
}

// code checks an optional two-letter country or language code ("pl" → "PL").
func (v *validator) code(field string, s *string, what string) *string {
	if s == nil {
		return nil
	}
	c := strings.ToUpper(strings.TrimSpace(*s))
	if c == "" {
		return nil
	}
	if !twoLetterCode.MatchString(c) {
		v.fail(field, fmt.Sprintf(`must be a two-letter %s code, e.g. "PL"`, what))
		return nil
	}
	return &c
}

func (v *validator) enum(field, s string, allowed []string, fallback string) string {
	value := strings.ToUpper(strings.TrimSpace(s))
	if value == "" {
		return fallback
	}
	if !slices.Contains(allowed, value) {
		v.fail(field, "must be one of "+strings.Join(allowed, ", "))
		return fallback
	}
	return value
}

func (v *validator) number(field string, n *int, minValue, maxValue int) *int {
	if n == nil {
		return nil
	}
	if *n < minValue || *n > maxValue {
		v.fail(field, fmt.Sprintf("must be between %d and %d", minValue, maxValue))
		return nil
	}
	value := *n
	return &value
}

// ValidateBirthDate checks an optional birth date the same way a profile does.
// It returns the trimmed date ("" → nil) or a *FieldError.
func ValidateBirthDate(s *string) (*string, error) {
	var v validator
	date := v.birthDate(s, time.Now().UTC())
	if v.err != nil {
		return nil, v.err
	}
	return date, nil
}

// birthDate checks an optional "YYYY-MM-DD" date of someone who is
// MinAge-MaxAge years old on the day of now.
func (v *validator) birthDate(s *string, now time.Time) *string {
	const field = "birthDate"
	d := strings.TrimSpace(deref(s))
	if d == "" {
		return nil
	}
	born, err := time.Parse(time.DateOnly, d)
	if err != nil {
		v.fail(field, `must be a real date like "2005-03-14" (YYYY-MM-DD)`)
		return nil
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	switch {
	case born.After(today):
		v.fail(field, "must not be in the future")
	case born.AddDate(MinAge, 0, 0).After(today):
		v.fail(field, fmt.Sprintf("you must be at least %d years old", MinAge))
	case !born.AddDate(MaxAge+1, 0, 0).After(today):
		v.fail(field, fmt.Sprintf("you must be at most %d years old", MaxAge))
	default:
		return &d
	}
	return nil
}

// rank checks the tier and its division: IRON..DIAMOND need a division 1-4
// (I-IV); MASTER and above, and no rank, have none.
func (v *validator) rank(tier *string, division *int) (*string, *int) {
	t := v.enum("rank", deref(tier), ranks, "")
	if t == "" {
		return nil, nil
	}
	if slices.Index(ranks, t) >= slices.Index(ranks, "MASTER") {
		return &t, nil
	}
	if division == nil || *division < 1 || *division > 4 {
		v.fail("rankDivision", "must be 1-4 (I-IV) for ranks from IRON to DIAMOND")
		return nil, nil
	}
	d := *division
	return &t, &d
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// enumList checks a list of enum values ("mid" → "MID"), keeping the order
// (for positions the first one is the main role). Blank entries are skipped,
// duplicates removed.
func (v *validator) enumList(field string, list []string, allowed []string) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		if strings.TrimSpace(s) == "" {
			continue
		}
		value := v.enum(field, s, allowed, "")
		if value == "" { // invalid: enum reported it
			return []string{}
		}
		if !slices.Contains(out, value) {
			out = append(out, value)
		}
	}
	return out
}

// languages checks ISO 639-1 codes ("en" → "EN"). Blank entries are skipped.
func (v *validator) languages(list []string) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		c := strings.ToUpper(strings.TrimSpace(s))
		if c == "" {
			continue
		}
		if !twoLetterCode.MatchString(c) {
			v.fail("languages", `must be two-letter language codes, e.g. "PL", "EN"`)
			return []string{}
		}
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	if len(out) > MaxLanguages {
		v.fail("languages", fmt.Sprintf("at most %d languages", MaxLanguages))
		return []string{}
	}
	return out
}

// tags cleans a list of short free-text values (champions, interests): blank
// ones are skipped, duplicates are found ignoring case.
func (v *validator) tags(field string, list []string, maxCount int) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		t := strings.TrimSpace(s)
		if t == "" {
			continue
		}
		if utf8.RuneCountInString(t) > MaxTagLength || hasControl(t, false) {
			v.fail(field, fmt.Sprintf("each must be at most %d characters long, on one line", MaxTagLength))
			return []string{}
		}
		if !slices.ContainsFunc(out, func(o string) bool { return strings.EqualFold(o, t) }) {
			out = append(out, t)
		}
	}
	if len(out) > maxCount {
		v.fail(field, fmt.Sprintf("at most %d", maxCount))
		return []string{}
	}
	return out
}
