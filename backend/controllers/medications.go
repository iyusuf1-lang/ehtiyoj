package controllers

import (
    "net/http"
    "ehtiyoz.uz/backend/config"
    "ehtiyoz.uz/backend/models"
    "github.com/gin-gonic/gin"
)

func GetMedications(c *gin.Context) {
    var medications []models.Medication

    category := c.Query("category")

    query := config.DB.Model(&models.Medication{}).Where("is_active = ?", true)

    if category != "" {
        query = query.Where("category = ?", category)
    }

    query.Find(&medications)

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data":    medications,
    })
}

func GetMedication(c *gin.Context) {
    id := c.Param("id")

    var medication models.Medication
    if err := config.DB.First(&medication, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Medication not found"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data":    medication,
    })
}

func CreateMedication(c *gin.Context) {
    var input models.Medication

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := config.DB.Create(&input).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create medication"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"success": true, "data": input})
}
