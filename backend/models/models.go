package models

import (
	"time"
)

// DataItem represents a data item in the system
type DataItem struct {
	ID        string    `json:"id"`
	Title     string    `json:"title" binding:"required"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateDataRequest represents the request body for creating data
type CreateDataRequest struct {
	Title string `json:"title" binding:"required"`
	Body  string `json:"body"`
}

// UpdateDataRequest represents the request body for updating data
type UpdateDataRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Count   int         `json:"count,omitempty"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Success bool   `json:"success"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Version string `json:"version"`
	Time    string `json:"time"`
} 