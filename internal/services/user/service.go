package user

import (
	"context"

	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
	"github.com/z-repos/template-api-go/internal/repositories/user"
)

type userService struct {
	userRepository user.IUserRepository
}

func NewUserService(userRepository user.IUserRepository) IUserService {
	return &userService{
		userRepository,
	}
}

func (s *userService) GetUser(ctx context.Context, id string) (*userDomain.User, error) {
	return s.userRepository.GetUser(ctx, id)
}
