package rest

import (
	"net/http"
	"time"

	"backend-service/internal/config"
	"backend-service/internal/handler"
	"backend-service/internal/repository"
	"backend-service/pkg/logger"

	"github.com/gin-gonic/gin"
)

type Server struct {
	config *config.Config
	router *gin.Engine
	server *http.Server
}

func NewServer(cfg *config.Config, userRepo repository.UserRepository) *Server {
	if cfg.Logger.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	userHandler := handler.NewUserHandler(userRepo)

	api := router.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
			users.GET("", userHandler.ListUsers)
		}

		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":    "healthy",
				"timestamp": time.Now().Format(time.RFC3339),
			})
		})
	}

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	return &Server{
		config: cfg,
		router: router,
		server: server,
	}
}

func (s *Server) Start() error {
	logger.GetLogger().WithField("port", s.config.Server.Port).Info("Starting REST API server")
	return s.server.ListenAndServe()
}

func (s *Server) Stop() error {
	logger.GetLogger().Info("Stopping REST API server")
	return s.server.Close()
}
