package service

import (
	"context"

	"github.com/clt-coding/TeamON/backend/internal/domain"
)

// ListingStore is what the listing service needs from the database
// (implemented by *repository.ListingRepository).
type ListingStore interface {
	Create(ctx context.Context, captainID string, in domain.ListingInput) (*domain.Listing, error)
	GetByID(ctx context.Context, id string) (*domain.Listing, error)
	Update(ctx context.Context, id, captainID string, in domain.ListingInput) (*domain.Listing, error)
	Close(ctx context.Context, id, captainID string) (*domain.Listing, error)
	Delete(ctx context.Context, id, captainID string) error
	List(ctx context.Context, f domain.ListingFilter) ([]domain.Listing, error)
}

type ListingService struct {
	listings ListingStore
}

func NewListingService(listings ListingStore) *ListingService {
	return &ListingService{listings: listings}
}

// ListingPage is one page of a listing search. NextCursor is "" on the last
// page.
type ListingPage struct {
	Listings   []domain.Listing
	NextCursor string
}

// Create validates and posts a listing of the signed-in player.
func (s *ListingService) Create(ctx context.Context, userID string, in domain.ListingInput) (*domain.Listing, error) {
	clean, err := in.Normalize()
	if err != nil {
		return nil, err
	}
	return s.listings.Create(ctx, userID, clean)
}

// Get returns a listing in any status. domain.ErrNotFound for an unknown or
// malformed id.
func (s *ListingService) Get(ctx context.Context, id string) (*domain.Listing, error) {
	if !domain.IsUUID(id) {
		return nil, domain.ErrNotFound
	}
	return s.listings.GetByID(ctx, id)
}

// List searches the listings (only ACTIVE ones, whatever the query says).
func (s *ListingService) List(ctx context.Context, q domain.ListingQuery) (*ListingPage, error) {
	f, err := q.Parse()
	if err != nil {
		return nil, err
	}
	f.Statuses = []string{domain.ListingActive}
	return s.page(ctx, f)
}

// ListMine lists the signed-in player's own listings; without a status
// filter both active and closed ones.
func (s *ListingService) ListMine(ctx context.Context, userID string, q domain.ListingQuery) (*ListingPage, error) {
	if len(q.Status) == 0 {
		q.Status = []string{domain.ListingActive, domain.ListingClosed}
	}
	f, err := q.Parse()
	if err != nil {
		return nil, err
	}
	f.Author, f.AuthorID = "", userID
	return s.page(ctx, f)
}

// page asks for one listing more than the page holds, to know whether there
// is a next page.
func (s *ListingService) page(ctx context.Context, f domain.ListingFilter) (*ListingPage, error) {
	limit := f.Limit
	f.Limit++
	list, err := s.listings.List(ctx, f)
	if err != nil {
		return nil, err
	}
	page := &ListingPage{Listings: list}
	if len(list) > limit {
		page.Listings = list[:limit]
		last := page.Listings[limit-1]
		page.NextCursor = domain.ListingCursor{CreatedAt: last.CreatedAt, ID: last.ID}.Encode()
	}
	return page, nil
}

// Update replaces the fields of the player's own active listing.
// domain.ErrNotOwner for someone else's, domain.ErrListingClosed for a
// closed one.
func (s *ListingService) Update(ctx context.Context, userID, id string, in domain.ListingInput) (*domain.Listing, error) {
	clean, err := in.Normalize()
	if err != nil {
		return nil, err
	}
	if _, err := s.ownActive(ctx, userID, id); err != nil {
		return nil, err
	}
	return s.listings.Update(ctx, id, userID, clean)
}

// Patch changes only the given fields of the player's own active listing;
// the others keep their values. The merged listing is checked like a new
// one. An empty patch returns the listing unchanged. domain.ErrNotOwner for
// someone else's, domain.ErrListingClosed for a closed one.
func (s *ListingService) Patch(ctx context.Context, userID, id string, p domain.ListingPatch) (*domain.Listing, error) {
	l, err := s.ownActive(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if p.IsEmpty() {
		return l, nil
	}
	clean, err := p.ApplyTo(l)
	if err != nil {
		return nil, err
	}
	return s.listings.Update(ctx, id, userID, clean)
}

// Close closes the player's own listing. Closing a closed listing returns it
// unchanged.
func (s *ListingService) Close(ctx context.Context, userID, id string) (*domain.Listing, error) {
	l, err := s.own(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if l.Status == domain.ListingClosed {
		return l, nil
	}
	return s.listings.Close(ctx, id, userID)
}

// Delete removes the player's own listing (with its applications).
func (s *ListingService) Delete(ctx context.Context, userID, id string) error {
	if _, err := s.own(ctx, userID, id); err != nil {
		return err
	}
	return s.listings.Delete(ctx, id, userID)
}

// own returns the listing if the player wrote it.
func (s *ListingService) own(ctx context.Context, userID, id string) (*domain.Listing, error) {
	l, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if l.Author.UserID != userID {
		return nil, domain.ErrNotOwner
	}
	return l, nil
}

func (s *ListingService) ownActive(ctx context.Context, userID, id string) (*domain.Listing, error) {
	l, err := s.own(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if l.Status != domain.ListingActive {
		return nil, domain.ErrListingClosed
	}
	return l, nil
}
