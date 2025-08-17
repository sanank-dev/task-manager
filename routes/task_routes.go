package routes

import (
	"github.com/Sanank-dev/task-manager/handlers"
	"github.com/Sanank-dev/task-manager/middleware"
	"github.com/gin-gonic/gin"
)

func TaskRoutes(r *gin.Engine) {
	
	tasks := r.Group("/task",middleware.RequireAuth())
	   {
        tasks.POST("/", handlers.CreateTask)
        tasks.GET("/", handlers.GetTask)
        tasks.PUT("/:id", handlers.UpdateTask)
        tasks.DELETE("/:id", handlers.DeleteTask)
    }
}
