package dependencies

import (
	"strings"

	"github.com/z-repos/template-api-go/internal/repositories/user"
	"github.com/z-repos/template-api-go/internal/services/collector"
	userService "github.com/z-repos/template-api-go/internal/services/user"
)

// Repository variables
var (
	UserRepository user.IUserRepository
)

// Service variables
var (
	UserService      userService.IUserService
	CollectorService collector.ICollectorService
)

// Init initializes all dependencies
func Init(scope string) {
	if strings.Contains(scope, PROD) {
		InitRepositories(PROD)
		InitServices(PROD)
		return
	}

	InitRepositories(BETA)
	InitServices(BETA)
}
