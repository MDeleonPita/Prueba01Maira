package main

import (
	"github.com/z-repos/template-api-go/cmd/api"
)

func main() {
	app := api.NewApplication()
	app.Run()
}
