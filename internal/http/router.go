package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/harish551/service-monitoring/internal/auth"
	promhttp "github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewRouter(handler *Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), PrometheusMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/register", handler.Register)
		authRoutes.POST("/login", handler.Login)
	}

	files := r.Group("/files")
	files.Use(auth.AuthMiddleware(handler.cfg.JWTSecret))
	{
		files.POST("", handler.UploadFile)
		files.GET("", handler.ListFiles)
		files.GET("/:id", handler.GetFile)
		files.GET("/:id/thumbnails", handler.ListThumbnails)
		files.GET("/:id/thumbnails/:size", handler.GetThumbnail)
	}

	return r
}
