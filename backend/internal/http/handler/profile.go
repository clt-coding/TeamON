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
		h.log.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "something went wrong, try again later")
	default:
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"profile": toOwnProfileJSON(p)})
	}
}

// ownProfileJSON is the owner's view of their profile, including Discord.
type ownProfileJSON struct {
	UserID            string    `json:"userId"`
	Username          *string   `json:"username"`
	Discord           *string   `json:"discord"`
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
	Bio               *string   `json:"bio"`
	FavoriteChampions []string  `json:"favoriteChampions"`
	Interests         []string  `json:"interests"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

func toOwnProfileJSON(p *domain.Profile) ownProfileJSON {
	return ownProfileJSON{
		UserID:            p.UserID,
		Username:          p.Username,
		Discord:           p.DiscordTag,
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
		Bio:               p.Bio,
		FavoriteChampions: nonNil(p.FavoriteChampions),
		Interests:         nonNil(p.Interests),
		CreatedAt:         p.CreatedAt,
		UpdatedAt:         p.UpdatedAt,
	}
}

// nonNil makes JSON show [] instead of null for an empty list.
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
