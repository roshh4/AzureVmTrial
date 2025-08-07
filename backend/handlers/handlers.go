package handlers

import (
	"net/http"
	"strconv"
	"time"

	"vmTry1-backend/models"
	"vmTry1-backend/storage"

	"github.com/gin-gonic/gin"
)

// Global storage instance
var dataStorage = storage.NewStorage()

// GetData returns all data items
func GetData(c *gin.Context) {
	data, err := dataStorage.GetAllItems()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to load data",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
		"count":   len(data),
	})
}

// GetDataByID returns a specific data item by ID
func GetDataByID(c *gin.Context) {
	id := c.Param("id")
	
	data, err := dataStorage.GetItemByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Item not found",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
	})
}

// CreateData creates a new data item
func CreateData(c *gin.Context) {
	var req models.CreateDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	now := time.Now()
	newItem := models.DataItem{
		ID:        "new-" + strconv.Itoa(now.Nanosecond()),
		Title:     req.Title,
		Body:      req.Body,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Save to storage
	if err := dataStorage.AddItem(newItem); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to save data",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Data created successfully",
		"data":    newItem,
	})
}

// UpdateData updates an existing data item
func UpdateData(c *gin.Context) {
	id := c.Param("id")
	var req models.UpdateDataRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	now := time.Now()
	updateItem := models.DataItem{
		ID:        id,
		Title:     req.Title,
		Body:      req.Body,
		UpdatedAt: now,
	}

	// Update in storage
	if err := dataStorage.UpdateItem(id, updateItem); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Failed to update data",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data updated successfully",
		"data":    updateItem,
	})
}

// DeleteData deletes a data item
func DeleteData(c *gin.Context) {
	id := c.Param("id")

	if err := dataStorage.DeleteItem(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Failed to delete data",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data deleted successfully",
		"id":      id,
	})
}

// HealthCheck returns server health status
func HealthCheck(c *gin.Context) {
	health := models.HealthResponse{
		Success: true,
		Status:  "ok",
		Message: "Server is running",
		Version: "1.0.0",
		Time:    time.Now().Format(time.RFC3339),
	}
	
	c.JSON(http.StatusOK, health)
} 