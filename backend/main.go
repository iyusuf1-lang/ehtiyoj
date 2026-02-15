package main

import (
    "log"
    "os"
    "ehtiyoz.uz/backend/config"
    "ehtiyoz.uz/backend/controllers"
    "ehtiyoz.uz/backend/middleware"
    "ehtiyoz.uz/backend/models"
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found")
    }

    // Initialize database
    config.ConnectDB()

    // Auto migrate
    config.DB.AutoMigrate(
        &models.User{},
        &models.Patient{},
        &models.Medication{},
        &models.Prescription{},
        &models.Diagnosis{},
    )

    // Create default admin
    config.CreateDefaultAdmin()

    // Setup router
    r := gin.Default()

    // CORS
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
    }))

    // Public routes
    auth := r.Group("/api/auth")
    {
        auth.POST("/register", controllers.Register)
        auth.POST("/login", controllers.Login)
        auth.POST("/refresh", controllers.RefreshToken)
    }

    // Protected routes
    protected := r.Group("/api")
    protected.Use(middleware.AuthMiddleware())
    {
        // Patients
        protected.GET("/patients", controllers.GetPatients)
        protected.GET("/patients/:id", controllers.GetPatient)
        protected.POST("/patients", controllers.CreatePatient)
        protected.PUT("/patients/:id", controllers.UpdatePatient)
        protected.DELETE("/patients/:id", controllers.DeletePatient)

        // Medications
        protected.GET("/medications", controllers.GetMedications)
        protected.GET("/medications/:id", controllers.GetMedication)

        // Reports
        protected.GET("/reports/export", controllers.ExportReport)
    }

    // Admin routes
    admin := r.Group("/api/admin")
    admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
    {
        admin.GET("/users", controllers.GetUsers)
        admin.POST("/medications", controllers.CreateMedication)
    }

    // Start server
    port := os.Getenv("PORT")
    if port == "" {
        port = "5000"
    }
    log.Printf("🚀 Server running on http://localhost:%s", port)
    r.Run(":" + port)
}
