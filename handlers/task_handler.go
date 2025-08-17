package handlers

import (
	"net/http"

	"github.com/Sanank-dev/task-manager/config"
	"github.com/Sanank-dev/task-manager/models"
	"github.com/gin-gonic/gin"
)

func CreateTask(c *gin.Context) {
	var task models.Task

	if err := c.ShouldBindBodyWithJSON(&task); err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}
	

	userID , _:= c.Get("user_id")
	task.UserID= userID.(uint)

	if err := config.DB.Create(&task).Error; err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}
	  c.JSON(http.StatusCreated, task)
}


func GetTask(c *gin.Context)  {
	var task []models.Task

	userID,_:= c.Get("user_id")

	config.DB.Where("user_id = ?", userID).Find(&task)
  c.JSON(http.StatusCreated, task)
}

func UpdateTask(c *gin.Context)  {
	
	var task models.Task
	var input models.Task

	id := c.Param("id")
	userID ,_ := c.Get("user_id")

	if err := config.DB.Where("id = ? AND user_id = ?",id,userID).First(&task).Error; err != nil{
		 c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
        return
	}

	if err := c.ShouldBindBodyWithJSON(&input);err != nil{
		  c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
	}
	config.DB.Model(&task).Updates(input)
	  c.JSON(http.StatusCreated, task)
}


func DeleteTask(c *gin.Context)  {
	var task models.Task

	id := c.Param("id")
	userID ,_ := c.Get("user_id")

	
    if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&task).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
        return
    }

	config.DB.Delete(&task)
	c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})

}