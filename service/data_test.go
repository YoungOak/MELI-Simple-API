package service

import (
	"context"
	"testing"
)

func TestGetAllItemNames(t *testing.T) {
	tests := []struct {
		name          string
		setupDB       func()
		expectedNames []string
		expectedErr   error
	}{
		{
			name: "successful retrieval of all item names",
		setupDB: func() {
			db = database{
				"MacBook Pro": {Name: "MacBook Pro", Price: "89999.00", Rating: 5},
				"Dell XPS": {Name: "Dell XPS", Price: "45999.00", Rating: 5},
				"Lenovo ThinkPad": {Name: "Lenovo ThinkPad", Price: "28999.00", Rating: 4},
			}
		},
			expectedNames: []string{"MacBook Pro", "Dell XPS", "Lenovo ThinkPad"},
			expectedErr:   nil,
		},
		{
			name: "single item in database",
		setupDB: func() {
			db = database{
				"ASUS ROG": {Name: "ASUS ROG", Price: "54999.00", Rating: 5},
			}
		},
			expectedNames: []string{"ASUS ROG"},
			expectedErr:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup database state
			tt.setupDB()

			ctx := context.Background()
			names, err := GetAllItemNames(ctx)

			if (tt.expectedErr == nil && err != nil) || (tt.expectedErr != nil && err == nil) {
				t.Errorf("expected error %v, got %v", tt.expectedErr, err)
			}

			if len(names) != len(tt.expectedNames) {
				t.Errorf("expected %d names, got %d", len(tt.expectedNames), len(names))
			}

			for i, name := range names {
				if i < len(tt.expectedNames) && name != tt.expectedNames[i] {
					t.Errorf("expected name %s at index %d, got %s", tt.expectedNames[i], i, name)
				}
			}
		})
	}
}

func TestGetItemsByNames(t *testing.T) {
	tests := []struct {
		name                string
		setupDB             func()
		mockGetItemsByNames func(context.Context, []string) ([]Item, error)
		inputNames          []string
		expectedItemCount   int
		expectedErr         error
		validateItems       func([]Item) bool
	}{
		{
			name: "retrieve two items by name",
		setupDB: func() {
			db = database{
				"MacBook Pro": {Name: "MacBook Pro", Price: "89999.00", Brand: "Apple", Rating: 5},
				"Dell XPS": {Name: "Dell XPS", Price: "45999.00", Brand: "Dell", Rating: 5},
				"Lenovo ThinkPad": {Name: "Lenovo ThinkPad", Price: "28999.00", Brand: "Lenovo", Rating: 4},
			}
		},
			inputNames:        []string{"MacBook Pro", "Dell XPS"},
			expectedItemCount: 2,
			expectedErr:       nil,
			validateItems: func(items []Item) bool {
				return len(items) == 2 && items[0].Name == "MacBook Pro" && items[1].Name == "Dell XPS"
			},
		},
		{
			name: "retrieve single item by name",
		setupDB: func() {
			db = database{
				"MacBook Pro": {Name: "MacBook Pro", Price: "89999.00", Brand: "Apple", Rating: 5},
				"Dell XPS": {Name: "Dell XPS", Price: "45999.00", Brand: "Dell", Rating: 5},
			}
		},
			inputNames:        []string{"MacBook Pro"},
			expectedItemCount: 1,
			expectedErr:       nil,
			validateItems: func(items []Item) bool {
				return len(items) == 1 && items[0].Name == "MacBook Pro" && items[0].Brand == "Apple"
			},
		},
		{
			name: "no items match the query",
		setupDB: func() {
			db = database{
				"MacBook Pro": {Name: "MacBook Pro", Price: "89999.00", Brand: "Apple", Rating: 5},
			}
		},
			inputNames:        []string{"NonExistentLaptop"},
			expectedItemCount: 0,
			expectedErr:       nil,
			validateItems: func(items []Item) bool {
				return len(items) == 0
			},
		},
		{
			name: "retrieve all items when multiple names provided",
		setupDB: func() {
			db = database{
				"Laptop A": {Name: "Laptop A", Price: "30000.00", Brand: "BrandA", Rating: 3},
				"Laptop B": {Name: "Laptop B", Price: "40000.00", Brand: "BrandB", Rating: 4},
				"Laptop C": {Name: "Laptop C", Price: "50000.00", Brand: "BrandC", Rating: 5},
			}
		},
			inputNames:        []string{"Laptop A", "Laptop B", "Laptop C"},
			expectedItemCount: 3,
			expectedErr:       nil,
			validateItems: func(items []Item) bool {
				return len(items) == 3 && items[0].Price == "30000.00" && items[1].Price == "40000.00" && items[2].Price == "50000.00"
			},
		},
		{
			name: "partial match: two out of three names exist",
		setupDB: func() {
			db = database{
				"Laptop A": {Name: "Laptop A", Price: "30000.00", Brand: "BrandA", Rating: 3},
				"Laptop B": {Name: "Laptop B", Price: "40000.00", Brand: "BrandB", Rating: 4},
			}
		},
			inputNames:        []string{"Laptop A", "Laptop B", "Laptop Z"},
			expectedItemCount: 2,
			expectedErr:       nil,
			validateItems: func(items []Item) bool {
				return len(items) == 2 && items[0].Name == "Laptop A" && items[1].Name == "Laptop B"
			},
		},
		{
			name: "empty item names query",
		setupDB: func() {
			db = database{
				"MacBook Pro": {Name: "MacBook Pro", Price: "89999.00", Brand: "Apple", Rating: 5},
			}
		},
			inputNames:        []string{},
			expectedItemCount: 0,
			expectedErr:       nil,
			validateItems: func(items []Item) bool {
				return len(items) == 0
			},
		},
		{
			name: "case-sensitive name matching",
		setupDB: func() {
			db = database{
				"MacBook Pro": {Name: "MacBook Pro", Price: "89999.00", Brand: "Apple", Rating: 5},
				"macbook pro": {Name: "macbook pro", Price: "45999.00", Brand: "Apple", Rating: 4},
			}
		},
			inputNames:        []string{"MacBook Pro"},
			expectedItemCount: 1,
			expectedErr:       nil,
			validateItems: func(items []Item) bool {
				return len(items) == 1 && items[0].Name == "MacBook Pro" && items[0].Price == "89999.00"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup database state
			tt.setupDB()

			ctx := context.Background()
			items, err := GetItemsByNames(ctx, tt.inputNames)

			if (tt.expectedErr == nil && err != nil) || (tt.expectedErr != nil && err == nil) {
				t.Errorf("expected error %v, got %v", tt.expectedErr, err)
			}

			if len(items) != tt.expectedItemCount {
				t.Errorf("expected %d items, got %d", tt.expectedItemCount, len(items))
			}

			if !tt.validateItems(items) {
				t.Errorf("items validation failed for test case: %s", tt.name)
			}
		})
	}
}
