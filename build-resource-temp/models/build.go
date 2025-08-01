package models

import (
    "time"
    "gorm.io/gorm"
)

type Build struct {
    ID         uint           `json:"id" gorm:"primaryKey"`
    CommitID   string         `json:"commit_id"`
    DockerTag  string         `json:"docker_tag"`
    Status     string         `json:"status"`
    StartTime  *time.Time     `json:"start_time"`
    EndTime    *time.Time     `json:"end_time"`
    CreatedAt  time.Time      `json:"created_at"`
    UpdatedAt  time.Time      `json:"updated_at"`
    DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
