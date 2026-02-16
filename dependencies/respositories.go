package dependencies

import "github.com/z-repos/template-api-go/internal/repositories/user"

// InitRepositories initializes all repository dependencies
func InitRepositories(env string) {
	UserRepository = user.NewUserRepository()
}

func NewClientRetryable(env string) {
	// return httpclient.NewRetryable(2,
	// 	httpclient.WithTimeout(time.Duration(clientConfigs[env].timeOut)*time.Second))
}
