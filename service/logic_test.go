package service

import (
	"context"
	"errors"
	"testing"
)

func TestListItems(t *testing.T) {
	tests := []struct {
		name                string
		mockGetAllItemNames func(context.Context) ([]string, error)
		expectedNames       []string
		expectedErr         error
	}{
		{
			name: "successful list items",
			mockGetAllItemNames: func(ctx context.Context) ([]string, error) {
				return []string{"MacBook Pro", "Dell XPS", "Lenovo ThinkPad"}, nil
			},
			expectedNames: []string{"MacBook Pro", "Dell XPS", "Lenovo ThinkPad"},
			expectedErr:   nil,
		},
		{
			name: "empty list",
			mockGetAllItemNames: func(ctx context.Context) ([]string, error) {
				return []string{}, nil
			},
			expectedNames: []string{},
			expectedErr:   nil,
		},
		{
			name: "database error",
			mockGetAllItemNames: func(ctx context.Context) ([]string, error) {
				return nil, errors.New("database connection failed")
			},
			expectedNames: nil,
			expectedErr:   errors.New("database connection failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock the underlying function
			originalGetAllItemNames := GetAllItemNames
			GetAllItemNames = tt.mockGetAllItemNames
			defer func() { GetAllItemNames = originalGetAllItemNames }()

			ctx := context.Background()
			names, err := listItems(ctx)

			if (tt.expectedErr == nil && err != nil) || (tt.expectedErr != nil && err == nil) {
				t.Errorf("expected error %v, got %v", tt.expectedErr, err)
			}
			if tt.expectedErr != nil && err != nil && err.Error() != tt.expectedErr.Error() {
				t.Errorf("expected error %v, got %v", tt.expectedErr, err)
			}

			if len(names) != len(tt.expectedNames) {
				t.Errorf("expected %d names, got %d", len(tt.expectedNames), len(names))
			}

			for i, name := range names {
				if name != tt.expectedNames[i] {
					t.Errorf("expected name %s, got %s", tt.expectedNames[i], name)
				}
			}
		})
	}
}

func TestCompareItems(t *testing.T) {
	tests := []struct {
		name                string
		mockGetItemsByNames func(context.Context, []string) ([]Item, error)
		inputNames          []string
		expectedErr         error
		expectedSummary     *ComparisonSummary
	}{
		{
			name: "successful comparison with two items",
			mockGetItemsByNames: func(ctx context.Context, names []string) ([]Item, error) {
				return []Item{
					{
						Name:   "Laptop A",
						Price:  "50000.00",
						Rating: 5,
						Specs: Specs{
							RAM:        16,
							Storage:    512,
							ScreenSize: 15.6,
						},
					},
					{
						Name:   "Laptop B",
						Price:  "60000.00",
						Rating: 4,
						Specs: Specs{
							RAM:        32,
							Storage:    1024,
							ScreenSize: 17.3,
						},
					},
				}, nil
			},
			inputNames:  []string{"Laptop A", "Laptop B"},
			expectedErr: nil,
			expectedSummary: &ComparisonSummary{
				Price:      "Laptop A",
				Rating:     "Laptop A",
				RAM:        "Laptop B",
				Storage:    "Laptop B",
				ScreenSize: "Laptop B",
			},
		},
		{
			name: "error when fetching items",
			mockGetItemsByNames: func(ctx context.Context, names []string) ([]Item, error) {
				return nil, errors.New("database error")
			},
			inputNames:      []string{"Laptop A"},
			expectedErr:     errors.New("error fetching items by name"),
			expectedSummary: nil,
		},
		{
			name: "error when comparing only one item",
			mockGetItemsByNames: func(ctx context.Context, names []string) ([]Item, error) {
				return []Item{
					{
						Name:   "Laptop A",
						Price:  "50000.00",
						Rating: 5,
					},
				}, nil
			},
			inputNames:      []string{"Laptop A"},
			expectedErr:     errors.New("unable to compare only one item"),
			expectedSummary: nil,
		},
		{
			name: "successful comparison with three items",
			mockGetItemsByNames: func(ctx context.Context, names []string) ([]Item, error) {
				return []Item{
					{
						Name:   "Laptop A",
						Price:  "50000.00",
						Rating: 5,
						Specs: Specs{
							RAM:        16,
							Storage:    512,
							ScreenSize: 15.6,
						},
					},
					{
						Name:   "Laptop B",
						Price:  "60000.00",
						Rating: 4,
						Specs: Specs{
							RAM:        32,
							Storage:    1024,
							ScreenSize: 17.3,
						},
					},
					{
						Name:   "Laptop C",
						Price:  "55000.00",
						Rating: 5,
						Specs: Specs{
							RAM:        32,
							Storage:    512,
							ScreenSize: 14.0,
						},
					},
				}, nil
			},
			inputNames:  []string{"Laptop A", "Laptop B", "Laptop C"},
			expectedErr: nil,
			expectedSummary: &ComparisonSummary{
				Price:      "Laptop A",
				Rating:     "Laptop A",
				RAM:        "Laptop B",
				Storage:    "Laptop B",
				ScreenSize: "Laptop B",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock the underlying function
			originalGetItemsByNames := GetItemsByNames
			GetItemsByNames = tt.mockGetItemsByNames
			defer func() { GetItemsByNames = originalGetItemsByNames }()

			ctx := context.Background()
			summary, items, err := compareItems(ctx, tt.inputNames)

			if (tt.expectedErr == nil && err != nil) || (tt.expectedErr != nil && err == nil) {
				t.Errorf("expected error %v, got %v", tt.expectedErr, err)
			}
			if tt.expectedErr != nil && err != nil && !contains(err.Error(), tt.expectedErr.Error()) {
				t.Errorf("expected error containing '%v', got '%v'", tt.expectedErr, err)
			}

			if tt.expectedErr == nil {
				if !compareSummaries(summary, tt.expectedSummary) {
					t.Errorf("summary mismatch\nExpected: %+v\nGot:      %+v", tt.expectedSummary, summary)
				}
				if len(items) == 0 {
					t.Errorf("expected items, got empty slice")
				}
			} else {
				if summary != nil {
					t.Errorf("expected nil summary on error, got: %+v", summary)
				}
			}
		})
	}
}

func TestBestPrice(t *testing.T) {
	tests := []struct {
		name          string
		itemA         *Item
		itemB         *Item
		itemC         *Item
		expectedName  string
		expectedPrice string
	}{
		{
			name:          "a is lowest price",
			itemA:         &Item{Name: "A", Price: "10000.00"},
			itemB:         &Item{Name: "B", Price: "20000.00"},
			itemC:         &Item{Name: "", Price: "0"},
			expectedName:  "A",
			expectedPrice: "10000.00",
		},
		{
			name:          "b is lowest price",
			itemA:         &Item{Name: "A", Price: "30000.00"},
			itemB:         &Item{Name: "B", Price: "15000.00"},
			itemC:         &Item{Name: "", Price: "0"},
			expectedName:  "B",
			expectedPrice: "15000.00",
		},
		{
			name:          "c is lowest price",
			itemA:         &Item{Name: "A", Price: "30000.00"},
			itemB:         &Item{Name: "B", Price: "25000.00"},
			itemC:         &Item{Name: "C", Price: "12000.00"},
			expectedName:  "C",
			expectedPrice: "12000.00",
		},
		{
			name:          "equal prices a and b, c is zero",
			itemA:         &Item{Name: "A", Price: "20000.00"},
			itemB:         &Item{Name: "B", Price: "20000.00"},
			itemC:         &Item{Name: "", Price: "0"},
			expectedName:  "B",
			expectedPrice: "20000.00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, price := bestPrice(tt.itemA, tt.itemB, tt.itemC)

			if name != tt.expectedName {
				t.Errorf("expected name %s, got %s", tt.expectedName, name)
			}
			if price != tt.expectedPrice {
				t.Errorf("expected price %s, got %s", tt.expectedPrice, price)
			}
		})
	}
}

func TestBestRating(t *testing.T) {
	tests := []struct {
		name         string
		itemA        *Item
		itemB        *Item
		itemC        *Item
		expectedName string
		expectedRate int8
	}{
		{
			name:         "a has best rating",
			itemA:        &Item{Name: "A", Rating: 5},
			itemB:        &Item{Name: "B", Rating: 3},
			itemC:        &Item{Name: "", Rating: 0},
			expectedName: "A",
			expectedRate: 5,
		},
		{
			name:         "b has best rating",
			itemA:        &Item{Name: "A", Rating: 3},
			itemB:        &Item{Name: "B", Rating: 5},
			itemC:        &Item{Name: "", Rating: 0},
			expectedName: "B",
			expectedRate: 5,
		},
		{
			name:         "c has best rating",
			itemA:        &Item{Name: "A", Rating: 2},
			itemB:        &Item{Name: "B", Rating: 3},
			itemC:        &Item{Name: "C", Rating: 5},
			expectedName: "C",
			expectedRate: 5,
		},
		{
			name:         "equal ratings a and b, c is zero",
			itemA:        &Item{Name: "A", Rating: 5},
			itemB:        &Item{Name: "B", Rating: 5},
			itemC:        &Item{Name: "", Rating: 0},
			expectedName: "B",
			expectedRate: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, rate := bestRating(tt.itemA, tt.itemB, tt.itemC)

			if name != tt.expectedName {
				t.Errorf("expected name %s, got %s", tt.expectedName, name)
			}
			if rate != tt.expectedRate {
				t.Errorf("expected rating %d, got %d", tt.expectedRate, rate)
			}
		})
	}
}

func TestBestRAM(t *testing.T) {
	tests := []struct {
		name         string
		itemA        *Item
		itemB        *Item
		itemC        *Item
		expectedName string
		expectedRAM  int
	}{
		{
			name:         "a has most RAM",
			itemA:        &Item{Name: "A", Specs: Specs{RAM: 32}},
			itemB:        &Item{Name: "B", Specs: Specs{RAM: 16}},
			itemC:        &Item{Name: "", Specs: Specs{RAM: 0}},
			expectedName: "A",
			expectedRAM:  32,
		},
		{
			name:         "b has most RAM",
			itemA:        &Item{Name: "A", Specs: Specs{RAM: 8}},
			itemB:        &Item{Name: "B", Specs: Specs{RAM: 64}},
			itemC:        &Item{Name: "", Specs: Specs{RAM: 0}},
			expectedName: "B",
			expectedRAM:  64,
		},
		{
			name:         "c has most RAM",
			itemA:        &Item{Name: "A", Specs: Specs{RAM: 16}},
			itemB:        &Item{Name: "B", Specs: Specs{RAM: 32}},
			itemC:        &Item{Name: "C", Specs: Specs{RAM: 64}},
			expectedName: "C",
			expectedRAM:  64,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, ram := bestRAM(tt.itemA, tt.itemB, tt.itemC)

			if name != tt.expectedName {
				t.Errorf("expected name %s, got %s", tt.expectedName, name)
			}
			if ram != tt.expectedRAM {
				t.Errorf("expected RAM %d, got %d", tt.expectedRAM, ram)
			}
		})
	}
}

func TestBestStorage(t *testing.T) {
	tests := []struct {
		name            string
		itemA           *Item
		itemB           *Item
		itemC           *Item
		expectedName    string
		expectedStorage int
	}{
		{
			name:            "a has most storage",
			itemA:           &Item{Name: "A", Specs: Specs{Storage: 1024}},
			itemB:           &Item{Name: "B", Specs: Specs{Storage: 512}},
			itemC:           &Item{Name: "", Specs: Specs{Storage: 0}},
			expectedName:    "A",
			expectedStorage: 1024,
		},
		{
			name:            "b has most storage",
			itemA:           &Item{Name: "A", Specs: Specs{Storage: 256}},
			itemB:           &Item{Name: "B", Specs: Specs{Storage: 2048}},
			itemC:           &Item{Name: "", Specs: Specs{Storage: 0}},
			expectedName:    "B",
			expectedStorage: 2048,
		},
		{
			name:            "c has most storage",
			itemA:           &Item{Name: "A", Specs: Specs{Storage: 512}},
			itemB:           &Item{Name: "B", Specs: Specs{Storage: 256}},
			itemC:           &Item{Name: "C", Specs: Specs{Storage: 1024}},
			expectedName:    "C",
			expectedStorage: 1024,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, storage := bestStorage(tt.itemA, tt.itemB, tt.itemC)

			if name != tt.expectedName {
				t.Errorf("expected name %s, got %s", tt.expectedName, name)
			}
			if storage != tt.expectedStorage {
				t.Errorf("expected storage %d, got %d", tt.expectedStorage, storage)
			}
		})
	}
}

func TestBestScreenSize(t *testing.T) {
	tests := []struct {
		name         string
		itemA        *Item
		itemB        *Item
		itemC        *Item
		expectedName string
		expectedSize float32
	}{
		{
			name:         "a has largest screen",
			itemA:        &Item{Name: "A", Specs: Specs{ScreenSize: 17.3}},
			itemB:        &Item{Name: "B", Specs: Specs{ScreenSize: 15.6}},
			itemC:        &Item{Name: "", Specs: Specs{ScreenSize: 0}},
			expectedName: "A",
			expectedSize: 17.3,
		},
		{
			name:         "b has largest screen",
			itemA:        &Item{Name: "A", Specs: Specs{ScreenSize: 13.3}},
			itemB:        &Item{Name: "B", Specs: Specs{ScreenSize: 17.3}},
			itemC:        &Item{Name: "", Specs: Specs{ScreenSize: 0}},
			expectedName: "B",
			expectedSize: 17.3,
		},
		{
			name:         "c has largest screen",
			itemA:        &Item{Name: "A", Specs: Specs{ScreenSize: 15.6}},
			itemB:        &Item{Name: "B", Specs: Specs{ScreenSize: 14.0}},
			itemC:        &Item{Name: "C", Specs: Specs{ScreenSize: 16.0}},
			expectedName: "C",
			expectedSize: 16.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, size := bestScreenSize(tt.itemA, tt.itemB, tt.itemC)

			if name != tt.expectedName {
				t.Errorf("expected name %s, got %s", tt.expectedName, name)
			}
			if size != tt.expectedSize {
				t.Errorf("expected size %f, got %f", tt.expectedSize, size)
			}
		})
	}
}

// Helper functions
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// compareSummaries compares two ComparisonSummary objects
func compareSummaries(actual, expected *ComparisonSummary) bool {
	if actual == nil && expected == nil {
		return true
	}
	if actual == nil || expected == nil {
		return false
	}
	return actual.Price == expected.Price &&
		actual.Rating == expected.Rating &&
		actual.RAM == expected.RAM &&
		actual.Storage == expected.Storage &&
		actual.ScreenSize == expected.ScreenSize
}
