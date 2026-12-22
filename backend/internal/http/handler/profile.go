package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/domain"
	"github.com/clt-coding/TeamON/backend/internal/http/httpx"
)

// ProfileService is what the profile handlers need (implemented by
// *service.ProfileService).
type ProfileService interface {
	GetOwn(ctx context.Context, userID string) (*domain.Profile, error)
	UpdateOwn(ctx context.Context, userID string, in domain.ProfileInput) (*domain.Profile, error)
	GetPublic(ctx context.Context, username string) (*domain.Profile, error)
}

type Profile struct {
	svc ProfileService
	log *slog.Logger
}

func NewProfile(svc ProfileService, log *slog.Logger) *Profile {
	return &Profile{svc: svc, log: log}
}

// GetMine handles GET /api/v1/me/profile.
// No profile yet → 200 {"profile": null}, so the frontend shows an empty form.
func (h *Profile) GetMine(w http.ResponseWriter, r *http.Request) {
	auth, ok := httpx.AuthFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
		return
	}

	p, err := h.svc.GetOwn(r.Context(), auth.UserID)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"profile": nil})
	case err != nil:
		h.writeError(w, r, err)
	default:
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"profile": toOwnProfileJSON(p)})
	}
}

// UpdateMine handles PUT /api/v1/me/profile: creates or replaces the
// signed-in player's profile and returns it as saved.
func (h *Profile) UpdateMine(w http.ResponseWriter, r *http.Request) {
	auth, ok := httpx.AuthFrom(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
		return
	}

	var req profileRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	p, err := h.svc.UpdateOwn(r.Context(), auth.UserID, req.toInput())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"profile": toOwnProfileJSON(p)})
}

// GetPlayer handles GET /api/v1/players/{username}: another player's public
// profile, without their Discord and birth date.
func (h *Profile) GetPlayer(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.GetPublic(r.Context(), r.PathValue("username"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"profile": toPublicProfileJSON(p)})
}

func (h *Profile) writeError(w http.ResponseWriter, r *http.Request, err error) {
	writeServiceError(w, r, h.log, err, "player not found")
}

// profileRequest is the body of PUT /me/profile. It uses the field names of
// the response; other fields (userId, username, age, createdAt…) are ignored, so
// the frontend may send back a profile it got from the API.
type profileRequest struct {
	Discord           *string  `json:"discord"`
	RiotID            *string  `json:"riotId"`
	CountryCode       *string  `json:"countryCode"`
	Rank              *string  `json:"rank"`
	RankDivision      *int     `json:"rankDivision"`
	Positions         []string `json:"positions"`
	Languages         []string `json:"languages"`
	Gender            string   `json:"gender"`
	BirthDate         *string  `json:"birthDate"`
	YearsPlaying      *int     `json:"yearsPlaying"`
	VoiceChat         string   `json:"voiceChat"`
	PlayStyle         string   `json:"playStyle"`
	LookingNow        bool     `json:"lookingNow"`
	Bio               *string  `json:"bio"`
	FavoriteChampions []string `json:"favoriteChampions"`
	Interests         []string `json:"interests"`
}

func (req profileRequest) toInput() domain.ProfileInput {
	return domain.ProfileInput{
		DiscordTag:        req.Discord,
		RiotID:            req.RiotID,
		CountryCode:       req.CountryCode,
		RankTier:          req.Rank,
		RankDivision:      req.RankDivision,
		Positions:         req.Positions,
		Languages:         req.Languages,
		Gender:            req.Gender,
		BirthDate:         req.BirthDate,
		YearsPlaying:      req.YearsPlaying,
		VoiceChatPref:     req.VoiceChat,
		PlayStyle:         req.PlayStyle,
		LookingNow:        req.LookingNow,
		Bio:               req.Bio,
		FavoriteChampions: req.FavoriteChampions,
		Interests:         req.Interests,
	}
}

// publicProfileJSON is what every signed-in player may see. It must never
// contain the Discord tag, the birth date, or that the player is INVISIBLE.
type publicProfileJSON struct {
	UserID            string    `json:"userId"`
	Username          *string   `json:"username"`
	RiotID            *string   `json:"riotId"`
	CountryCode       *string   `json:"countryCode"`
	Rank              *string   `json:"rank"`
	RankDivision      *int      `json:"rankDivision"`
	Positions         []string  `json:"positions"`
	Languages         []string  `json:"languages"`
	Gender            string    `json:"gender"`
	Age               *int      `json:"age"`
	YearsPlaying      *int      `json:"yearsPlaying"`
	VoiceChat         string    `json:"voiceChat"`
	PlayStyle         string    `json:"playStyle"`
	LookingNow        bool      `json:"lookingNow"`
	Bio               *string   `json:"bio"`
	FavoriteChampions []string  `json:"favoriteChampions"`
	Interests         []string  `json:"interests"`
	AvatarURL         *string   `json:"avatarUrl"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// ownProfileJSON is the owner's view of their profile: the public one plus
// Discord, the birth date and the status they picked.
type ownProfileJSON struct {
	publicProfileJSON
	Discord        *string `json:"discord"`
	BirthDate      *string `json:"birthDate"`
	PresenceStatus string  `json:"presenceStatus"`
}

func toPublicProfileJSON(p *domain.Profile) publicProfileJSON {
	return publicProfileJSON{
		UserID:            p.UserID,
		Username:          p.Username,
		RiotID:            p.RiotID,
		CountryCode:       p.CountryCode,
		Rank:              p.RankTier,
		RankDivision:      p.RankDivision,
		Positions:         nonNil(p.Positions),
		Languages:         nonNil(p.Languages),
		Gender:            p.Gender,
		Age:               p.Age,
		YearsPlaying:      p.YearsPlaying,
		VoiceChat:         p.VoiceChatPref,
		PlayStyle:         p.PlayStyle,
		LookingNow:        p.LookingNow,
		Bio:               p.Bio,
		FavoriteChampions: nonNil(p.FavoriteChampions),
		Interests:         nonNil(p.Interests),
		AvatarURL:         avatarURL(p.AvatarID),
		Status:            p.Presence.Status(),
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
}

func toOwnProfileJSON(p *domain.Profile) ownProfileJSON {
	return ownProfileJSON{
		publicProfileJSON: toPublicProfileJSON(p),
		Discord:           p.DiscordTag,
		BirthDate:         p.BirthDate,
		PresenceStatus:    p.Presence.Chosen,
	}
}

// avatarURL is the path of the avatar image, or nil without an avatar.
func avatarURL(id *string) *string {
	if id == nil {
		return nil
	}
	url := domain.AvatarURL(*id)
	return &url
}

// nonNil makes JSON show [] instead of null for an empty list.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
