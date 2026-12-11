package key

import (
	"context"
	"time"

	keyrepo "github.com/weeb-vip/key-management-service/internal/db/repositories/key"
	"github.com/weeb-vip/key-management-service/internal/errors"
)

type KeyServiceImpl interface {
	FindByID(ctx context.Context, id string) (*keyrepo.Key, error)
	FetchActiveKeys(ctx context.Context) ([]*keyrepo.Key, error)
	Create(ctx context.Context, publicKey string) (*keyrepo.Key, error)
	CleanupKeys(ctx context.Context, hoursBefore int) error
}

// DefaultRetentionWindow is how far back FetchActiveKeys looks unless
// configured otherwise. See config.KeyConfig for how it was chosen.
const DefaultRetentionWindow = 7 * 24 * time.Hour

type KeyService struct {
	Repository      keyrepo.KeyRepositoryImpl
	retentionWindow time.Duration
	now             func() time.Time
}

type Option func(*KeyService)

// WithRetentionWindow sets how far back, by creation time, FetchActiveKeys
// looks. Zero or negative disables the filter.
func WithRetentionWindow(window time.Duration) Option {
	return func(k *KeyService) {
		k.retentionWindow = window
	}
}

// WithClock replaces the clock used to compute the retention cutoff.
func WithClock(now func() time.Time) Option {
	return func(k *KeyService) {
		k.now = now
	}
}

func NewKeyService(keyRepository keyrepo.KeyRepositoryImpl, opts ...Option) KeyServiceImpl {
	service := &KeyService{
		Repository:      keyRepository,
		retentionWindow: DefaultRetentionWindow,
		now:             time.Now,
	}
	for _, opt := range opts {
		opt(service)
	}

	return service
}

// FindByID returns the key with the given id, or errors.ErrKeyNotFound when
// no such key exists.
func (k *KeyService) FindByID(ctx context.Context, id string) (*keyrepo.Key, error) {
	key, err := k.Repository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if key == nil {
		return nil, errors.ErrKeyNotFound
	}

	return key, nil
}

// FetchActiveKeys returns the keys created within the retention window: the
// only ones that can still verify an unexpired token. Older keys stay stored
// (archive-keys removes them) but are not served.
func (k *KeyService) FetchActiveKeys(ctx context.Context) ([]*keyrepo.Key, error) {
	var since time.Time
	if k.retentionWindow > 0 {
		since = k.now().UTC().Add(-k.retentionWindow)
	}

	return k.Repository.FindKeysCreatedSince(ctx, since)
}

// Create stores a public key and returns it with its generated identifier.
func (k *KeyService) Create(ctx context.Context, publicKey string) (*keyrepo.Key, error) {
	return k.Repository.Create(ctx, &keyrepo.Key{Body: publicKey})
}

// CleanupKeys removes every key created more than hoursBefore hours ago.
func (k *KeyService) CleanupKeys(ctx context.Context, hoursBefore int) error {
	createdBefore := time.Now().UTC().Add(-time.Duration(hoursBefore) * time.Hour)

	return k.Repository.CleanupKeys(ctx, createdBefore)
}
