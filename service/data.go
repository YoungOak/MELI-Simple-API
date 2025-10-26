package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"os"
	"slices"
)

// item represents a laptop product
type Item struct {
	Name        string `json:"name"`
	ImageURL    string `json:"image_url"`
	Brand       string `json:"brand"`
	Description string `json:"description"`
	Price       string `json:"price"`  // Price in MXN
	Rating      int8   `json:"rating"` // Rating from 0 to 5
	Specs       Specs  `json:"specs"`
}

// Specifications contains the technical details of a laptop
type Specs struct {
	CPU        string  `json:"cpu"`              // CPU name and version
	RAM        int     `json:"ram_capacity"`     // RAM capacity in GB
	Storage    int     `json:"storage_capacity"` // Storage capacity in GB
	GPU        *string `json:"gpu,omitempty"`    // GPU name and version (optional)
	ScreenSize float32 `json:"screen_size"`      // Screen size in inches
}

var (
	// Function signature variables to enable mocking
	GetAllItemNames func(context.Context) ([]string, error)         = getAllItemNames
	GetItemsByNames func(context.Context, []string) ([]Item, error) = getItemsByNames
)

// NOTE: Usually here would be a DAO or something simmilar to interface with the DB queries.
// But s this is just a plain json file, each function calls up the entire DB.

// This global will serve as a kind of live cache, to reduce io operations on disk.
type database map[string]Item

var db database

// loadDatabase reads and parses the db.json file
func loadDatabase() error {
	if len(db) != 0 {
		// If db has already been instantiated, leave it as is and return.
		return nil
	}

	data, err := os.ReadFile("db.json")
	if err != nil {
		return err
	}

	var items []Item
	err = json.Unmarshal(data, &items)
	if err != nil {
		return err
	}

	db = make(database, len(items))
	for _, item := range items {
		db[item.Name] = item
	}

	return nil
}

// getAllItemNames returns a list of all item names from the database
func getAllItemNames(ctx context.Context) ([]string, error) {
	err := loadDatabase()
	if err != nil {
		slog.ErrorContext(ctx, "Error loading database", "error", err)
		return nil, err
	}

	// Simple collection of all names. On a true DB this would be a query.
	// And if the DB is very extensive, this call would either be paginated or not exist at all.
	return slices.Collect(maps.Keys(db)), nil
}

// getItemsByNames returns a list of items matching the given names
func getItemsByNames(ctx context.Context, names []string) ([]Item, error) {
	err := loadDatabase()
	if err != nil {
		slog.ErrorContext(ctx, "Error loading database", "error", err)
		return nil, err
	}

	// We obtain the items based on the hash map where they are stored. On a true DB this would be a filtered query.
	var result []Item
	for _, name := range names {
		item, found := db[name]
		if !found {
			slog.WarnContext(ctx, "item not found in database", "item", name)
		} else {
			result = append(result, item)
		}
	}

	return result, nil
}
