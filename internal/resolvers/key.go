package resolvers

import (
	"context"

	"github.com/weeb-vip/key-management-service/internal/errors"
	"github.com/weeb-vip/key-management-service/internal/logger"

	"github.com/weeb-vip/key-management-service/graph/model"
	keyrepo "github.com/weeb-vip/key-management-service/internal/db/repositories/key"
	"github.com/weeb-vip/key-management-service/internal/services/key"
)

// Keys returns the keys within the retention window, i.e. those that can
// still verify a live token.
func Keys(ctx context.Context, keyService key.KeyServiceImpl) ([]*model.Key, error) {
	keys, err := keyService.FetchActiveKeys(ctx)
	if err != nil {
		return nil, clientError(ctx, "keys", err)
	}

	result := make([]*model.Key, 0, len(keys))
	for _, k := range keys {
		result = append(result, ToGraphQL(k))
	}

	return result, nil
}

// RegisterPublicKey stores a public key and returns it.
func RegisterPublicKey(ctx context.Context, keyService key.KeyServiceImpl, publicKey string) (*model.Key, error) {
	created, err := keyService.Create(ctx, publicKey)
	if err != nil {
		// No key is returned unless it was committed.
		return nil, clientError(ctx, "registerPublicKey", err)
	}

	return ToGraphQL(created), nil
}

// KeyByID resolves a single key, and backs the federated entity lookup.
func KeyByID(ctx context.Context, keyService key.KeyServiceImpl, id string) (*model.Key, error) {
	found, err := keyService.FindByID(ctx, id)
	if err != nil {
		return nil, clientError(ctx, "findKeyByID", err)
	}

	return ToGraphQL(found), nil
}

// ToGraphQL maps a stored key onto its GraphQL representation.
func ToGraphQL(k *keyrepo.Key) *model.Key {
	return &model.Key{
		ID:   k.ID,
		Body: k.Body,
	}
}

// clientError passes domain errors through and replaces anything else with
// errors.ErrInternal after logging it.
func clientError(ctx context.Context, operation string, err error) error {
	if _, isDomain := errors.CodeOf(err); isDomain {
		return err
	}

	log := logger.FromCtx(ctx)
	log.Error().Err(err).Str("operation", operation).Msg("key operation failed")

	return errors.ErrInternal
}
