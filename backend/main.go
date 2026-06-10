package main

import (
	"jwt-auth-api/controllers"
	"jwt-auth-api/middleware"
	"jwt-auth-api/models"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func initDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("auth.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	DB.AutoMigrate(&models.User{})
	controllers.DB = DB
}

func main() {
	initDB()
	router := gin.Default()

	// 🛡️ NATIVE CORS INTERCEPTOR 
	// This opens up communication channel access for your separate frontend folder layout
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	router.POST("/signup", controllers.Signup)
	router.POST("/login", controllers.Login)

	authorized := router.Group("/")
	authorized.Use(middleware.RequireAuth)
	{
		authorized.GET("/profile", controllers.GetProfile)
		authorized.GET("/users", controllers.GetAllUsers)
	}

	router.Run(":8080")
}