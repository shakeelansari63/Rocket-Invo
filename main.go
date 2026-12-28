package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"rocket-invo/internal/database"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed icon.png
var appIcon []byte

var version = "dev"

func main() {
	dbPath, err := database.DefaultPath()
	if err != nil {
		log.Fatalf("resolve database path: %v", err)
	}

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	app := application.New(application.Options{
		Name:        "Rocket Invo",
		Description: "Rocket Invo - Small Business Billing & Invoicing",
		Icon:        appIcon,
		Services: []application.Service{
			application.NewService(NewDashboardService(db)),
			application.NewService(NewCustomerService(db)),
			application.NewService(NewProductService(db)),
			application.NewService(NewServiceService(db)),
			application.NewService(NewInvoiceService(db)),
			application.NewService(NewSettingsService(db)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Rocket Invo",
		Width:            1300,
		Height:           850,
		MinWidth:         1000,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(255, 255, 255),
		Linux: application.LinuxWindow{
			Icon: appIcon,
		},
		URL: "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
