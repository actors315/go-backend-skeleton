package main

import (
	"github.com/actors315/go-backend-skeleton/api/route"
	"github.com/actors315/go-backend-skeleton/bootstrap"
)

func main() {
	app := bootstrap.NewApplication()
	app.SetupRoutes(route.SetupRoutes)
	app.Run()
}