package handlers

import (
	"net/http"
	"todo-server/models"
	"github.com/gin-gonic/gin"
)


var Users = []models.User{
	{
		ID:       "user-1",
		UserName: "ashwani",
		Email:    "ashwani@example.com",
		Password: "123456",

	},
}


func GetUsers(c *gin.Context){
	c.JSON(http.StatusOK, Users)
}

func GetUserByID(c *gin.Context){
     userID := c.Param("userId")

	 for _, user := range Users {
		if user.ID == userID {
			c.JSON(http.StatusOK , user)
		}
	 }

	 c.JSON(http.StatusNotFound, gin.H{
		"error":"user not found",
	 })
}

func CreateUser(c *gin.Context){
	var newUser models.User


	if err :=c.ShouldBindBodyWithJSON(&newUser); err!=nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
    Users = append(Users , newUser)

	c.JSON(http.StatusCreated, newUser)
} 

func GetUserWithTodos(c *gin.Context) {
	userID := c.Param("userId")

	var foundUser *models.User

	for _, user := range Users {
		if user.ID == userID {
			foundUser = &user
			break
		}
	}

	if foundUser == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "user not found",
		})
		return
	}

	userTodos := []models.Todo{}

	for _, todo := range Todos {
		if todo.UserId == userID {
			userTodos = append(userTodos, todo)
		}
	}

	response := models.UserWithTodos{
		ID:       foundUser.ID,
		UserName: foundUser.UserName,
		Email:    foundUser.Email,
		Todos:    userTodos,
	}

	c.JSON(http.StatusOK, response)
}