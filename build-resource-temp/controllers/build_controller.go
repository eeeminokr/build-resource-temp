package controllers

import (
    "net/http"
    "time"
    "github.com/gin-gonic/gin"
    "build-tracker/database"
    "build-tracker/models"
)

func CreateBuild(c *gin.Context) {
    var build models.Build
    if err := c.ShouldBindJSON(&build); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    database.DB.Create(&build)
    c.JSON(http.StatusOK, build)
}

func GetBuild(c *gin.Context) {
    var build models.Build
    id := c.Param("id")

    if err := database.DB.First(&build, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Build not found"})
        return
    }
    c.JSON(http.StatusOK, build)
}

func UpdateBuild(c *gin.Context) {
    var build models.Build
    id := c.Param("id")

    if err := database.DB.First(&build, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Build not found"})
        return
    }

    var updateData map[string]interface{}
    if err := c.ShouldBindJSON(&updateData); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if updateData["status"] == "SUCCESS" {
        now := time.Now()
        updateData["end_time"] = &now
    }
    database.DB.Model(&build).Updates(updateData)
    c.JSON(http.StatusOK, build)
}

func DeleteBuild(c *gin.Context) {
    id := c.Param("id")
    if err := database.DB.Delete(&models.Build{}, id).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "삭제 실패"})
        return
    }
    c.Status(http.StatusNoContent)
}
