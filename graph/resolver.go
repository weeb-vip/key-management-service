package graph

import (
	"context"

	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/internal/services/key"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	Config     config.Config
	KeyService key.KeyServiceImpl
	Context    context.Context
}
