package main

import (
    "gin-api/database"
    "gin-api/handlers"
    "log"

    "github.com/gin-gonic/gin"
)

func main() {

    database.ConnectDatabase()


    router := gin.Default()


    router.Use(gin.Logger())
    router.Use(gin.Recovery())


    v1 := router.Group("/api/v1")
    {
        users := v1.Group("/users")
        {
            users.GET("", handlers.GetUsers)
            users.GET("/paginated", handlers.GetUsersPaginated)
            users.GET("/:id", handlers.GetUser)
            users.POST("", handlers.CreateUser)
            users.PUT("/:id", handlers.UpdateUser)
            users.DELETE("/:id", handlers.DeleteUser)
        }
    }


    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "status": "OK",
            "message": "Server is running",
        })
    })


    log.Println("Server starting on :8080")
    if err := router.Run(":8080"); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}