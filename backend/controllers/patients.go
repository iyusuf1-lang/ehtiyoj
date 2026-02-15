package controllers

import (
    "net/http"
    "ehtiyoz.uz/backend/config"
    "ehtiyoz.uz/backend/models"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

func GetPatients(c *gin.Context) {
    var patients []models.Patient
    
    // Pagination
    page := c.DefaultQuery("page", "1")
    limit := c.DefaultQuery("limit", "20")
    search := c.Query("search")
    
    query := config.DB.Model(&models.Patient{})
    
    if search != "" {
        query = query.Where("full_name ILIKE ? OR pinfl ILIKE ?", "%"+search+"%", "%"+search+"%")
    }
    
    query.Find(&patients)
    
    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data": gin.H{
            "patients": patients,
            "total":    len(patients),
            "page":     page,
            "limit":    limit,
        },
    })
}

func GetPatient(c *gin.Context) {
    id := c.Param("id")
    
    var patient models.Patient
    if err := config.DB.First(&patient, "id = ?", id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data": patient,
    })
}

func CreatePatient(c *gin.Context) {
    var input models.Patient
    
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    input.ID = uuid.New()
    
    if err := config.DB.Create(&input).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create patient"})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{
        "success": true,
        "data": input,
    })
}

func UpdatePatient(c *gin.Context) {
    id := c.Param("id")
    
    var patient models.Patient
    if err := config.DB.First(&patient, "id = ?", id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Patient not found"})
        return
    }
    
    var input models.Patient
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    config.DB.Model(&patient).Updates(input)
    
    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "data": patient,
    })
}

func DeletePatient(c *gin.Context) {
    id := c.Param("id")
    
    if err := config.DB.Delete(&models.Patient{}, "id = ?", id).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete patient"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "message": "Patient deleted",
    })
}
