package controllers

import (
    "net/http"
    "time"
    "ehtiyoz.uz/backend/config"
    "ehtiyoz.uz/backend/models"
    "ehtiyoz.uz/backend/utils"
    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
    "github.com/google/uuid"
)

type RegisterInput struct {
    Email     string `json:"email" binding:"required,email"`
    Password  string `json:"password" binding:"required,min=6"`
    FullName  string `json:"fullName" binding:"required"`
    Phone     string `json:"phone"`
}

type LoginInput struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

func Register(c *gin.Context) {
    var input RegisterInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Check if user exists
    var existingUser models.User
    if err := config.DB.Where("email = ?", input.Email).First(&existingUser).Error; err == nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Email already registered"})
        return
    }

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
        return
    }

    // Create user
    user := models.User{
        ID:       uuid.New(),
        Email:    input.Email,
        Password: string(hashedPassword),
        FullName: input.FullName,
        Phone:    input.Phone,
        Role:     "doctor",
        IsActive: true,
    }

    if err := config.DB.Create(&user).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
        return
    }

    // Generate token
    token, err := utils.GenerateToken(user.ID.String(), user.Email, user.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data": gin.H{
            "token": token,
            "user": gin.H{
                "id":       user.ID,
                "email":    user.Email,
                "fullName": user.FullName,
                "role":     user.Role,
            },
        },
    })
}

func Login(c *gin.Context) {
    var input LoginInput
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Find user
    var user models.User
    if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
        return
    }

    // Check password
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
        return
    }

    // Update last login
    now := time.Now()
    user.LastLogin = &now
    config.DB.Save(&user)

    // Generate token
    token, err := utils.GenerateToken(user.ID.String(), user.Email, user.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    // Generate refresh token
    refreshToken := utils.GenerateRefreshToken()

    // Save refresh token
    user.RefreshToken = refreshToken
    config.DB.Save(&user)

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data": gin.H{
            "token":        token,
            "refreshToken": refreshToken,
            "user": gin.H{
                "id":       user.ID,
                "email":    user.Email,
                "fullName": user.FullName,
                "role":     user.Role,
            },
        },
    })
}

func RefreshToken(c *gin.Context) {
    var input struct {
        RefreshToken string `json:"refreshToken" binding:"required"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Find user with refresh token
    var user models.User
    if err := config.DB.Where("refresh_token = ?", input.RefreshToken).First(&user).Error; err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
        return
    }

    // Generate new token
    token, err := utils.GenerateToken(user.ID.String(), user.Email, user.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data": gin.H{
            "token": token,
        },
    })
}
