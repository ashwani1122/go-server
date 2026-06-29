package main

import (
	"todo-server/routes"
    "github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {


	r := gin.Default()
    
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		// AllowCredentials: true,
	}))
	routes.RegisterRoutes(r)

	r.Run(":8080")
}