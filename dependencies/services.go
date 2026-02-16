package dependencies

import (
	"github.com/z-repos/template-api-go/internal/services/collector"
	"github.com/z-repos/template-api-go/internal/services/user"
)

func InitServices(env string) {
	UserService = user.NewUserService(UserRepository)
	CollectorService = collector.NewCollectorService(UserService)
}
