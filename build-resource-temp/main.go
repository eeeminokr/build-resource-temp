package main

import (
    "github.com/gin-gonic/gin"
    "build-tracker/database"
    "build-tracker/controllers"
)

func main() {
    database.Connect()

    r := gin.Default()

    r.POST("/builds", controllers.CreateBuild)
    r.GET("/builds/:id", controllers.GetBuild)
    r.PUT("/builds/:id", controllers.UpdateBuild)
    r.DELETE("/builds/:id", controllers.DeleteBuild)

    r.Run(":8080")
}
