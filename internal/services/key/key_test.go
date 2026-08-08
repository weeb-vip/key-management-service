package key_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	keyrepo "github.com/weeb-vip/key-management-service/internal/db/repositories/key"
	"github.com/weeb-vip/key-management-service/internal/errors"
	keyservice "github.com/weeb-vip/key-management-service/internal/services/key"
	"github.com/weeb-vip/key-management-service/mocks"
)

func TestKeyService_Create(t *testing.T) {
	t.Parallel()
	t.Run("stores the public key and returns it with an id", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)
		ctrl := gomock.NewController(t)

		repository := mocks.NewMockKeyRepositoryImpl(ctrl)
		repository.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, input *keyrepo.Key) (*keyrepo.Key, error) {
				return &keyrepo.Key{
					ID:        "key_something",
					Body:      input.Body,
					CreatedAt: time.Now().UTC(),
				}, nil
			})

		service := keyservice.NewKeyService(repository)

		created, err := service.Create(context.TODO(), "my-public-key")
		a.NoError(err)
		a.Equal("my-public-key", created.Body)
		a.Equal("key_something", created.ID)
	})
}

func TestKeyService_FetchAllKeys(t *testing.T) {
	t.Parallel()
	t.Run("returns every key the repository holds", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)
		ctrl := gomock.NewController(t)

		repository := mocks.NewMockKeyRepositoryImpl(ctrl)
		repository.EXPECT().
			FindAllKeys(gomock.Any()).
			Return([]*keyrepo.Key{
				{ID: "key_1", Body: "1"},
				{ID: "key_2", Body: "2"},
			}, nil)

		service := keyservice.NewKeyService(repository)

		keys, err := service.FetchAllKeys(context.TODO())
		a.NoError(err)
		a.Len(keys, 2)
		a.Equal("key_1", keys[0].ID)
		a.Equal("1", keys[0].Body)
		a.Equal("key_2", keys[1].ID)
		a.Equal("2", keys[1].Body)
	})
}

func TestKeyService_FindByID(t *testing.T) {
	t.Parallel()
	t.Run("returns the key when it exists", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)
		ctrl := gomock.NewController(t)

		repository := mocks.NewMockKeyRepositoryImpl(ctrl)
		repository.EXPECT().
			FindByID(gomock.Any(), "key_1").
			Return(&keyrepo.Key{ID: "key_1", Body: "1"}, nil)

		service := keyservice.NewKeyService(repository)

		found, err := service.FindByID(context.TODO(), "key_1")
		a.NoError(err)
		a.Equal("key_1", found.ID)
	})

	t.Run("returns a key not found error when it does not exist", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)
		ctrl := gomock.NewController(t)

		repository := mocks.NewMockKeyRepositoryImpl(ctrl)
		repository.EXPECT().
			FindByID(gomock.Any(), "key_missing").
			Return(nil, nil)

		service := keyservice.NewKeyService(repository)

		found, err := service.FindByID(context.TODO(), "key_missing")
		a.Nil(found)
		a.ErrorIs(err, errors.ErrKeyNotFound)

		code, ok := errors.CodeOf(err)
		a.True(ok)
		a.Equal("KEY_NOT_FOUND_EXCEPTION", code)
	})
}

func TestKeyService_CleanupKeys(t *testing.T) {
	t.Parallel()
	t.Run("asks the repository to remove keys older than the ttl", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)
		ctrl := gomock.NewController(t)

		repository := mocks.NewMockKeyRepositoryImpl(ctrl)
		repository.EXPECT().
			CleanupKeys(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, createdBefore time.Time) error {
				a.WithinDuration(time.Now().UTC().Add(-time.Hour), createdBefore, time.Minute)

				return nil
			})

		service := keyservice.NewKeyService(repository)

		a.NoError(service.CleanupKeys(context.TODO(), 1))
	})
}
