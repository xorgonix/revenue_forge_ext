package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/plugins/migratecmd"

	"revenueforge/internal/collections"
	"revenueforge/internal/seed"
)

type appConfig struct {
	Server struct {
		Address  string `json:"address"`
		Port     string `json:"port"`
		Email    string `json:"email"`
		Password string `json:"password"`
	} `json:"server"`
	LLMProvider struct {
		ApiKey      string  `json:"api_key"`
		BaseURL     string  `json:"base_url"`
		ModelName   string  `json:"model_name"`
		Temperature float64 `json:"temperature"`
	} `json:"llm_provider"`
}

func main() {
	configData, err := os.ReadFile("app_config.json")
	if err != nil {
		log.Fatal("app_config.json not found")
	}

	var cfg appConfig
	if err := json.Unmarshal(configData, &cfg); err != nil {
		log.Fatalf("app_config.json is invalid: %v", err)
	}

	if cfg.Server.Port != "" && cfg.Server.Port != "8090" {
		addr := cfg.Server.Address
		if addr == "" {
			addr = "0.0.0.0"
		}
		if len(os.Args) == 1 || os.Args[1] == "serve" {
			os.Args = append(os.Args, "--http", fmt.Sprintf("%s:%s", addr, cfg.Server.Port))
		}
	}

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

		migratePanelTranscripts(e.App)

		allSuperusers, _ := e.App.FindAllRecords("_superusers")
		if len(allSuperusers) == 0 && cfg.Server.Email != "" {
			collection, _ := e.App.FindCollectionByNameOrId("_superusers")
			record := core.NewRecord(collection)
			record.Set("email", cfg.Server.Email)
			record.Set("password", cfg.Server.Password)
			record.Set("passwordConfirm", cfg.Server.Password)
			if err := e.App.Save(record); err != nil {
				log.Printf("failed to create superuser: %v", err)
			} else {
				log.Printf("created superuser: %s", cfg.Server.Email)
			}
		}

		return e.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
