package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/reshap0318/go-boilerplate/internal/handlers"
)

// RegisterApplicationRoutes registers protected application routes.
func RegisterApplicationRoutes(r *gin.RouterGroup, handlers *handlers.Handlers) {
	applications := r.Group("/applications")
	{
		applications.POST("", handlers.ApplicationCreate)
		applications.GET("", handlers.ApplicationGetAll)
		applications.GET("/:id", handlers.ApplicationGetByID)
		applications.PUT("/:id", handlers.ApplicationUpdate)
		applications.DELETE("/:id", handlers.ApplicationDelete)
	}
}
