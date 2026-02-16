package api

import (
	"github.com/z-repos/template-api-go/dependencies"
	"github.com/z-repos/template-api-go/internal/utils"
	"github.com/z-repos/toolkit-go/http"
)

type Application struct {
	HttpServer *http.HTTPServer
}

func NewApplication() *Application {
	a := &Application{
		HttpServer: http.NewHTTPServer(),
	}
	return a
}

func (a *Application) Run() error {

	a.InitializeDependencies()
	a.SetupRoutes()
	if err := a.HttpServer.Run(); err != nil {
		utils.LoggerError.Error("Failed to run application: " + err.Error())
		panic(err)
	}
	utils.LoggerInfo.Info("Server initialized successfully")
	return nil
}

func (a *Application) Environment() string {
	return utils.GetEnvOrDefault("ENVIRONMENT", "development")
}

func (a *Application) InitializeDependencies() {
	utils.InitLogger()
	dependencies.Init(a.Environment())
}
