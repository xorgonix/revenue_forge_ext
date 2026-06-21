package main

import (
	"log"
	"os"
	"strings"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"

	"revenueforge/internal/collections"
	"revenueforge/internal/seed"
)

func main() {
	app := pocketbase.New()

	isGoRun := strings.HasPrefix(os.Args[0], os.TempDir())
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Automigrate: isGoRun,
	})

	seed.RegisterCommand(app)

	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		if err := collections.Setup(e.App); err != nil {
			log.Printf("collections setup warning: %v", err)
		}

		setupRoutes(e)

		return nil
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
