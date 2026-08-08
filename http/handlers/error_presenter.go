package handlers

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"github.com/weeb-vip/key-management-service/internal/errors"
)

// ErrorPresenter surfaces the code of a domain error under extensions.code,
// so clients can branch on KEY_NOT_FOUND_EXCEPTION or OPERATION_NOT_PERMITTED
// rather than on the message.
func ErrorPresenter(ctx context.Context, err error) *gqlerror.Error {
	gqlErr := graphql.DefaultErrorPresenter(ctx, err)

	code, found := errors.CodeOf(err)
	if !found {
		return gqlErr
	}

	if gqlErr.Extensions == nil {
		gqlErr.Extensions = map[string]interface{}{}
	}
	gqlErr.Extensions["code"] = code

	return gqlErr
}
