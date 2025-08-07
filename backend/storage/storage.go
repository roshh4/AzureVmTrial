package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"vmTry1-backend/models"
)

// Storage handles JSON file operations
type Storage struct {
	filePath string
	mutex    sync.RWMutex
}

// NewStorage creates a new storage instance
func NewStorage() *Storage {
	return &Storage{
		filePath: "data.json",
	}
}

// LoadData loads data from JSON file
func (s *Storage) LoadData() ([]models.DataItem, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	// Check if file exists
	if _, err := os.Stat(s.filePath); os.IsNotExist(err) {
		// Return empty slice if file doesn't exist
		return []models.DataItem{}, nil
	}

	// Read file
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Parse JSON
	var items []models.DataItem
	if len(data) > 0 {
		if err := json.Unmarshal(data, &items); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	}

	return items, nil
}

// SaveData saves data to JSON file
func (s *Storage) SaveData(items []models.DataItem) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Create directory if it doesn't exist
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	// Write to file
	if err := os.WriteFile(s.filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// AddItem adds a new item to storage
func (s *Storage) AddItem(item models.DataItem) error {
	items, err := s.LoadData()
	if err != nil {
		return err
	}

	items = append(items, item)
	return s.SaveData(items)
}

// UpdateItem updates an existing item
func (s *Storage) UpdateItem(id string, updatedItem models.DataItem) error {
	items, err := s.LoadData()
	if err != nil {
		return err
	}

	// Find and update item
	for i, item := range items {
		if item.ID == id {
			items[i] = updatedItem
			return s.SaveData(items)
		}
	}

	return fmt.Errorf("item with ID %s not found", id)
}

// DeleteItem deletes an item by ID
func (s *Storage) DeleteItem(id string) error {
	items, err := s.LoadData()
	if err != nil {
		return err
	}

	// Filter out the item to delete
	var newItems []models.DataItem
	for _, item := range items {
		if item.ID != id {
			newItems = append(newItems, item)
		}
	}

	return s.SaveData(newItems)
}

// GetItemByID gets a specific item by ID
func (s *Storage) GetItemByID(id string) (*models.DataItem, error) {
	items, err := s.LoadData()
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.ID == id {
			return &item, nil
		}
	}

	return nil, fmt.Errorf("item with ID %s not found", id)
}

// GetAllItems gets all items
func (s *Storage) GetAllItems() ([]models.DataItem, error) {
	return s.LoadData()
} 