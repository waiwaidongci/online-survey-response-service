package router

import (
	"github.com/gin-gonic/gin"

	"survey-api/internal/config"
	"survey-api/internal/handler"
	"survey-api/internal/middleware"
)

func New(cfg config.Config, h *handler.Handler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/healthz", h.Health)

	public := r.Group("/api/v1")
	public.GET("/surveys/:id", h.PublicSurvey)
	public.POST("/surveys/:id/submissions", h.Submit)

	admin := r.Group("/api/v1/admin")
	admin.POST("/login", h.Login)

	protected := admin.Group("")
	protected.Use(middleware.AdminAuth(cfg.JWTSecret))
	{
		protected.GET("/surveys", h.ListSurveys)
		protected.POST("/surveys", h.CreateSurvey)
		protected.GET("/surveys/:id", h.GetSurvey)
		protected.PATCH("/surveys/:id", h.UpdateSurvey)
		protected.POST("/surveys/:id/questions", h.CreateQuestion)
		protected.PUT("/questions/:id", h.UpdateQuestion)
		protected.DELETE("/questions/:id", h.DeleteQuestion)
		protected.POST("/surveys/:id/publish", h.PublishSurvey)
		protected.POST("/surveys/:id/close", h.CloseSurvey)
		protected.GET("/surveys/:id/submissions", h.ListSubmissions)
		protected.GET("/surveys/:id/stats", h.Stats)
		protected.GET("/surveys/:id/export", h.Export)
	}

	return r
}
