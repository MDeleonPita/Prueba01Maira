package user

import (
	"context"

	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
)

type IUserRepository interface {
	GetUser(ctx context.Context, id string) (*userDomain.User, error)
}
