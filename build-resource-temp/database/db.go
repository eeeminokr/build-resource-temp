package database

import (
    "fmt"
    "log"
    "os"
    "time"

    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "build-tracker/models"
)

var DB *gorm.DB

func Connect() {
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASS"),
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_NAME"),
    )

    var db *gorm.DB
    var err error

for i := 1; i <= 40; i++ {
    db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err == nil {
        log.Println("DB 연결 성공")
        break
    }
    log.Printf("DB 연결 실패 (%d/40): %v", i, err)
    time.Sleep(3 * time.Second)
}

    if err != nil {
        log.Fatalf("최종 DB 연결 실패: %v", err)
    }

    // 마이그레이션
    err = db.AutoMigrate(&models.Build{})
    if err != nil {
        log.Fatalf("마이그레이션 실패: %v", err)
    }

    DB = db
}

