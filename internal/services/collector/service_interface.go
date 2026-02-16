package collector

import (
	"context"

	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
)

type ICollectorService interface {
	GetUser(ctx context.Context, id string) (*userDomain.User, error)
}
