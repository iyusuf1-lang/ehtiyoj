package controllers

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

// GetUsers returns a simple list placeholder. Implement as needed.
func GetUsers(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"success": true, "data": []interface{}{}})
}

// ExportReport placeholder
func ExportReport(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"success": true, "message": "Export not implemented"})
}
