package main

import (
	"github.com/Sanank-dev/task-manager/config"
	"github.com/Sanank-dev/task-manager/models"
	"github.com/Sanank-dev/task-manager/routes"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var DB *gorm.DB

func main()  {
	
	config.ConnectDB()
	DB = config.DB

	DB.AutoMigrate(&models.User{},&models.Task{})

	r := gin.Default()
	routes.AuthRoutes(r)
	routes.TaskRoutes(r)

	r.Run(":8080")
}