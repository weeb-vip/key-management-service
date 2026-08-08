package key

import (
	"context"
	"time"

	keyrepo "github.com/weeb-vip/key-management-service/internal/db/repositories/key"
	"github.com/weeb-vip/key-management-service/internal/errors"
)

type KeyServiceImpl interface {
	FindByID(ctx context.Context, id string) (*keyrepo.Key, error)
	FetchAllKeys(ctx context.Context) ([]*keyrepo.Key, error)
	Create(ctx context.Context, publicKey string) (*keyrepo.Key, error)
	CleanupKeys(ctx context.Context, hoursBefore int) error
}

type KeyService struct {
	Repository keyrepo.KeyRepositoryImpl
}

func NewKeyService(keyRepository keyrepo.KeyRepositoryImpl) KeyServiceImpl {
	return &KeyService{
		Repository: keyRepository,
	}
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

func (k *KeyService) FetchAllKeys(ctx context.Context) ([]*keyrepo.Key, error) {
	return k.Repository.FindAllKeys(ctx)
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
