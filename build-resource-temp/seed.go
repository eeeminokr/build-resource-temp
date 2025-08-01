package main

import (
    "build-tracker/database"
    "build-tracker/models"
    "time"
)

func main() {
    database.Connect()

    now := time.Now()
    database.DB.Create(&models.Build{
        CommitID:  "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
        DockerTag: "my-app:1.0.0",
        Status:    "PENDING",
        StartTime: &now,
    })
}
