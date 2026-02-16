package api

import (
	d "github.com/z-repos/template-api-go/dependencies"
	"github.com/z-repos/template-api-go/internal/handlers/user"
)

func (a *Application) SetupRoutes() {
	a.HttpServer.Get("/users/{id}", user.NewHTTPHandler(d.CollectorService).GetUser)
}
