package domain

import "time"

// Profile is a player's gaming profile (player_profiles, 1:1 with users).
// DiscordTag is PRIVATE: only the owner may see it (and, later, the other
// side of an ACCEPTED application).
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
	Age               *int
	YearsPlaying      *int
	VoiceChatPref     string
	PlayStyle         string
	Bio               *string
	FavoriteChampions []string
	Interests         []string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
