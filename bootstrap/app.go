package bootstrap

import (
	"log"

	"github.com/gin-gonic/gin"
)

type Application struct {
	Router *gin.Engine
	Config Config
	DB     *Database
}

func NewApplication() *Application {
	// Load configuration
	config, err := LoadConfig(".")
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}
	
	// Set Gin mode
	gin.SetMode(config.ServerMode)
	
	// Initialize router
	router := gin.Default()
	
	// Connect to database
	db, err := ConnectDB(&config)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run database migrations
	if err := db.Migrate(); err != nil {
		log.Fatal("Failed to run database migrations:", err)
	}
	
	return &Application{
		Router: router,
		Config: config,
		DB:     db,
	}
}

func (app *Application) SetupRoutes(setupFunc func(*gin.Engine, *Database)) {
	setupFunc(app.Router, app.DB)
}

func (app *Application) Run() {
	log.Printf("Server starting on port %s", app.Config.ServerPort)
	app.Router.Run(":" + app.Config.ServerPort)
}