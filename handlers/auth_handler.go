package handlers

import (
	"net/http"

	"github.com/Sanank-dev/task-manager/config"
	"github.com/Sanank-dev/task-manager/models"
	"github.com/Sanank-dev/task-manager/utils"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func SignUp(c *gin.Context) {

	var input models.User

	if err := c.ShouldBindBodyWithJSON(&input); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password),14)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	input.Password = string(hashedPassword)

	result := config.DB.Create(&input)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

		c.JSON(http.StatusCreated, gin.H{"message": "User Created"})

}

func LogIn(c *gin.Context)  {
	var input models.User
	var user models.User

	if err := c.ShouldBindBodyWithJSON(&input); err != nil{
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Where("email= ?", input.Email).First(&user)

	if user.ID == 0{
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Incorrect Password"})
		return
	}

	token , err := utils.GenerateJwt(user.ID)
	if err != nil{
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Failed to Generate Token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Login Sucessfull ", "token": token})
}