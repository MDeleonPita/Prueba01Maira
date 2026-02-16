package collector

import (
	"context"

	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
	"github.com/z-repos/template-api-go/internal/services/user"
)

// collectorService implements the ICollectorService interface
type collectorService struct {
	userService user.IUserService
}

// NewCollectorService creates a new instance of collectorService
func NewCollectorService(userService user.IUserService) ICollectorService {
	return &collectorService{
		userService,
	}
}

func (s *collectorService) GetUser(ctx context.Context, id string) (*userDomain.User, error) {
	return s.userService.GetUser(ctx, id)
}
