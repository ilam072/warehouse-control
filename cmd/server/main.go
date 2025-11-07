package main

import (
	"context"
	"github.com/ilam072/warehouse-control/internal/config"
	itemrepo "github.com/ilam072/warehouse-control/internal/item/repo/postgres"
	itemrest "github.com/ilam072/warehouse-control/internal/item/rest"
	itemservice "github.com/ilam072/warehouse-control/internal/item/service"
	"github.com/ilam072/warehouse-control/internal/middlewares"
	userrepo "github.com/ilam072/warehouse-control/internal/user/repo/postgres"
	userrest "github.com/ilam072/warehouse-control/internal/user/rest"
	userservice "github.com/ilam072/warehouse-control/internal/user/service"
	"github.com/ilam072/warehouse-control/internal/validator"
	"github.com/ilam072/warehouse-control/pkg/db"
	"github.com/ilam072/warehouse-control/pkg/jwt"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Initialize logger
	zlog.Init()

	// Context
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	// Initialize config
	cfg := config.MustLoad()

	// Connect to DB
	DB, err := db.OpenDB(cfg.DB)
	if err != nil {
		zlog.Logger.Fatal().Err(err).Msg("failed to connect to DB")
	}

	manager := jwt.NewManager([]byte(cfg.JWT.Secret))

	// Initialize validator
	v := validator.New()

	// Initialize user and item repositories
	userRepo := userrepo.New(DB)
	itemRepo := itemrepo.New(DB)

	// Initialize user and item services
	user := userservice.NewUser(userRepo, manager, cfg.JWT.TokenTTL)
	item := itemservice.NewItem(itemRepo)

	// Initialize user and item handlers
	userHandler := userrest.NewUserHandler(user, v)
	itemHandler := itemrest.NewItemHandler(item, v)

	// Initialize Gin engine and set routes
	engine := ginext.New("")
	engine.Use(ginext.Logger())
	engine.Use(ginext.Recovery())
	engine.Use(middlewares.CORS())

	auth := engine.Group("/auth")
	// user
	auth.POST("sign-up", userHandler.SignUp)
	auth.POST("sign-in", userHandler.SignIn)
	auth.PATCH("/users/:id/role", middlewares.RequireRoles("admin"), userHandler.UpdateRole)

	api := engine.Group("/api", middlewares.Auth(manager))
	// items
	api.POST("/items", middlewares.RequireRoles("admin"), itemHandler.CreateItem)
	api.GET("/items/:id", middlewares.RequireRoles("admin", "manager", "viewer"), itemHandler.GetItemByID)
	api.GET("/items", middlewares.RequireRoles("admin", "manager", "viewer"), itemHandler.GetAllItems)
	api.PUT("/items/:id", middlewares.RequireRoles("admin", "manager"), itemHandler.UpdateItem)
	api.DELETE("/items/:id", middlewares.RequireRoles("admin"), itemHandler.DeleteItem)
	api.GET("/items/:id/history", middlewares.RequireRoles("admin", "manager", "viewer"), itemHandler.GetItemHistory) //query параметры ?from=2025-11-01&to=2025-11-06&user_id=...&action=UPDATE
	api.GET("/items/:id/diff", middlewares.RequireRoles("admin", "manager", "viewer"), itemHandler.GetDiff)           // query параметры ?history_id1=123&history_id2=124

	// Initialize and start http server
	server := &http.Server{
		Addr:    cfg.Server.HTTPPort,
		Handler: engine,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil {
			zlog.Logger.Fatal().Err(err).Msg("failed to listen start http server")
		}
	}()

	<-ctx.Done()

	// Graceful shutdown
	withTimeout, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := server.Shutdown(withTimeout); err != nil {
		zlog.Logger.Error().Err(err).Msg("server shutdown failed")
	}

	if err := DB.Master.Close(); err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to close master database")
	}
}
