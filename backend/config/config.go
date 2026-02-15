package config

import (
    "fmt"
    "log"
    "os"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "ehtiyoz.uz/backend/models"
)

var DB *gorm.DB

func ConnectDB() {
    var err error
    
    // Database connection string
    dsn := fmt.Sprintf(
        "host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Tashkent",
        getEnv("DB_HOST", "localhost"),
        getEnv("DB_USER", "postgres"),
        getEnv("DB_PASSWORD", "postgres"),
        getEnv("DB_NAME", "ehtiyoz"),
        getEnv("DB_PORT", "5432"),
    )

    // Connect to database
    DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }

    fmt.Println("✅ Database connected")
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func CreateDefaultAdmin() {
    var count int64
    DB.Model(&models.User{}).Where("role = ?", "admin").Count(&count)
    
    if count == 0 {
        hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
        
        admin := models.User{
            Email:     "admin@ehtiyoz.uz",
            Password:  string(hashedPassword),
            FullName:  "System Administrator",
            Role:      "admin",
            IsActive:  true,
        }
        
        DB.Create(&admin)
        fmt.Println("✅ Default admin created")
    }
}
