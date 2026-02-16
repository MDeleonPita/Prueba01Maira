package user

import (
	"context"

	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
)

type userRepository struct {
}

func NewUserRepository() IUserRepository {
	return &userRepository{}
}

func (r *userRepository) GetUser(ctx context.Context, id string) (*userDomain.User, error) {
	// Aquí puedes usar el contexto para operaciones de DB, timeouts, etc.
	// Ejemplo: db.QueryContext(ctx, ...)
	return &userDomain.User{
		ID:   id,
		Name: "John Doe",
	}, nil
}
