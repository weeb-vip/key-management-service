package resolvers_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	keyrepo "github.com/weeb-vip/key-management-service/internal/db/repositories/key"
	"github.com/weeb-vip/key-management-service/internal/resolvers"
	"github.com/weeb-vip/key-management-service/mocks"
)

func TestKeys(t *testing.T) {
	t.Parallel()
	t.Run("returns the keys held by the service", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)
		ctrl := gomock.NewController(t)

		keyService := mocks.NewMockKeyServiceImpl(ctrl)
		keyService.EXPECT().
			FetchActiveKeys(gomock.Any()).
			Return([]*keyrepo.Key{
				{ID: "id1", Body: "body1"},
				{ID: "id2", Body: "body2"},
			}, nil)

		keys, err := resolvers.Keys(context.TODO(), keyService)
		a.NoError(err)
		a.Len(keys, 2)
		a.Equal("id1", keys[0].ID)
		a.Equal("body1", keys[0].Body)
		a.Equal("id2", keys[1].ID)
		a.Equal("body2", keys[1].Body)
	})

	t.Run("returns an empty list when there are no keys", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)
		ctrl := gomock.NewController(t)

		keyService := mocks.NewMockKeyServiceImpl(ctrl)
		keyService.EXPECT().FetchActiveKeys(gomock.Any()).Return(nil, nil)

		keys, err := resolvers.Keys(context.TODO(), keyService)
		a.NoError(err)
		a.Empty(keys)
	})
}

func TestRegisterPublicKey(t *testing.T) {
	t.Parallel()
	t.Run("passes the public key through to the service", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)
		ctrl := gomock.NewController(t)

		keyService := mocks.NewMockKeyServiceImpl(ctrl)
		keyService.EXPECT().
			Create(gomock.Any(), "my-public-key").
			Return(&keyrepo.Key{ID: "key_something", Body: "my-public-key"}, nil)

		created, err := resolvers.RegisterPublicKey(context.TODO(), keyService, "my-public-key")
		a.NoError(err)
		a.Equal("my-public-key", created.Body)
		a.Equal("key_something", created.ID)
	})
}
