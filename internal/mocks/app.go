package mocks

import (
	"os"

	dependencies "github.com/z-repos/template-api-go/dependencies"
	utils "github.com/z-repos/template-api-go/internal/utils"
)

func StartMockApp() {
	scope := "test"
	os.Setenv("SCOPE", scope)
	utils.InitLogger()
	dependencies.Init(scope)
}
