package routes

import (
	"github.com/Sanank-dev/task-manager/handlers"
	"github.com/gin-gonic/gin"
)

func AuthRoutes(r *gin.Engine) {

	r.POST("/signup",handlers.SignUp)
	r.POST("/signup",handlers.LogIn)
}