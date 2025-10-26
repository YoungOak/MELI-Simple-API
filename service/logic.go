package service

import (
	"context"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
)

var (
	// Function signature variables to enable mocking
	ListItems    func(context.Context) ([]string, error)                             = listItems
	CompareItems func(context.Context, []string) (*ComparisonSummary, []Item, error) = compareItems
)

// This struct serves as the state of comparison for each compare request. It keeps track of the top item on each field.
type comparison struct {
	Price struct {
		name  string
		value string
	}
	Rating struct {
		name  string
		value int8
	}
	// Ignoring CPU as the DB only stores supperficial info
	RAM struct {
		name  string
		value int
	}
	Storage struct {
		name  string
		value int
	}
	// Ignoring GPU as the DB only stores supperficial info
	ScreenSize struct {
		name  string
		value float32
	}
}

// This struct reflects only the result of the comparison, sharing each category top contender as well as the overall winner.
type ComparisonSummary struct {
	Winner     string `json:"winner"`
	Price      string `json:"bestPrice"`
	Rating     string `json:"bestRating"`
	RAM        string `json:"bestRAM"`
	Storage    string `json:"bestStorage"`
	ScreenSize string `json:"bestScreenSize"`
}

// This function only serves as a pass-through as there is no logic needed.
func listItems(ctx context.Context) ([]string, error) {
	return GetAllItemNames(ctx)
}

// This function comprehends the main comparison logic, handling either one or multiple items to be compared after the data has been fetched.
func compareItems(ctx context.Context, names []string) (*ComparisonSummary, []Item, error) {
	items, err := GetItemsByNames(ctx, names)
	switch {
	case err != nil:
		errMsg := fmt.Sprintf("error fetching items by name: %v", err)
		slog.ErrorContext(ctx, errMsg)
		return nil, nil, fmt.Errorf("%v", errMsg)
	case len(items) == 1:
		errMsg := fmt.Sprintf("unable to compare only one item, must compare 2 or more: %v", items[0].Name)
		slog.ErrorContext(ctx, errMsg)
		return nil, nil, fmt.Errorf("%v", errMsg)
	}
	slog.DebugContext(ctx, fmt.Sprintf("found %v items out of %v", len(items), len(names)))

	// Compare all found items.
	var last Item
	var cmp = comparison{}
	slog.DebugContext(ctx, "starting item comparison")
	for idx, item := range items {
		if idx == 0 {
			// On the first run, there is not yet something to compare with. Wait until the second run.
			last = item
			continue
		}
		cmp.Price.name, cmp.Price.value = bestPrice(&item, &last, &Item{Name: cmp.Price.name, Price: cmp.Price.value})
		cmp.Rating.name, cmp.Rating.value = bestRating(&item, &last, &Item{Name: cmp.Rating.name, Rating: cmp.Rating.value})
		cmp.RAM.name, cmp.RAM.value = bestRAM(&item, &last, &Item{Name: cmp.RAM.name, Specs: Specs{RAM: cmp.RAM.value}})
		cmp.Storage.name, cmp.Storage.value = bestStorage(&item, &last, &Item{Name: cmp.Storage.name, Specs: Specs{Storage: cmp.Storage.value}})
		cmp.ScreenSize.name, cmp.ScreenSize.value = bestScreenSize(&item, &last, &Item{Name: cmp.ScreenSize.name, Specs: Specs{ScreenSize: cmp.ScreenSize.value}})
	}

	// There is no issue with having 3 more 'fors' here, as the are of constant time based on number of fields, not number of items.
	// Count winner names to identify overall winner
	counts := make(map[string]int)
	winners := []string{cmp.Price.name, cmp.Rating.name, cmp.RAM.name, cmp.Storage.name, cmp.ScreenSize.name}
	for _, s := range winners {
		counts[s]++
	}

	// Find the most repeated based on max count, and potential repeats of max counts.
	var maxCount int
	for _, count := range counts {
		if count > maxCount {
			maxCount = count
		}
	}

	var mostRepeated []string
	for name, count := range counts {
		if count == maxCount {
			mostRepeated = append(mostRepeated, name)
		}
	}

	// Constructing the final comparison, with one or more winners.
	summary := &ComparisonSummary{
		Winner:     strings.Join(mostRepeated, ","),
		Price:      cmp.Price.name,
		Rating:     cmp.Rating.name,
		RAM:        cmp.RAM.name,
		Storage:    cmp.Storage.name,
		ScreenSize: cmp.ScreenSize.name,
	}
	return summary, items, err
}

// bestPrice returns the name and value of the lowest item price.
func bestPrice(a, b, c *Item) (name, price string) {
	// To avoid floating point errors, the big package is used.
	// Ignoring errors as the values come from DB which is trusted to have valid values.
	valueA, _ := new(big.Rat).SetString(a.Price)
	valueB, _ := new(big.Rat).SetString(b.Price)
	valueC, _ := new(big.Rat).SetString(c.Price)
	if valueA.Cmp(valueB) == -1 {
		// a < b
		switch {
		case valueC == nil || valueC.RatString() == "0":
			return a.Name, a.Price
		case valueA.Cmp(valueC) == -1:
			return a.Name, a.Price
		default:
			return c.Name, c.Price
		}
	} else {
		// b < a
		switch {
		case valueC == nil || valueC.RatString() == "0":
			return b.Name, b.Price
		case valueB.Cmp(valueC) == -1:
			return b.Name, b.Price
		default:
			return c.Name, c.Price
		}
	}
}

// bestRating returns the name and value of the highest rated item.
func bestRating(a, b, c *Item) (name string, rating int8) {
	if a.Rating > b.Rating {
		switch {
		case a.Rating > c.Rating:
			return a.Name, a.Rating
		default:
			return c.Name, c.Rating
		}
	} else {
		switch {
		case b.Rating > c.Rating:
			return b.Name, b.Rating
		default:
			return c.Name, c.Rating
		}
	}
}

// bestRAM returns the name and value of the item with the most RAM.
func bestRAM(a, b, c *Item) (name string, rating int) {
	if a.Specs.RAM > b.Specs.RAM {
		switch {
		case a.Specs.RAM > c.Specs.RAM:
			return a.Name, a.Specs.RAM
		default:
			return c.Name, c.Specs.RAM
		}
	} else {
		switch {
		case b.Specs.RAM > c.Specs.RAM:
			return b.Name, b.Specs.RAM
		default:
			return c.Name, c.Specs.RAM
		}
	}
}

// bestStorage returns the name and value of the item with the most Storage.
func bestStorage(a, b, c *Item) (name string, rating int) {
	if a.Specs.Storage > b.Specs.Storage {
		switch {
		case a.Specs.Storage > c.Specs.Storage:
			return a.Name, a.Specs.Storage
		default:
			return c.Name, c.Specs.Storage
		}
	} else {
		switch {
		case b.Specs.Storage > c.Specs.Storage:
			return b.Name, b.Specs.Storage
		default:
			return c.Name, c.Specs.Storage
		}
	}
}

// bestScreenSize returns the name and value of the item with the most ScreenSize.
func bestScreenSize(a, b, c *Item) (name string, rating float32) {
	if a.Specs.ScreenSize > b.Specs.ScreenSize {
		switch {
		case a.Specs.ScreenSize > c.Specs.ScreenSize:
			return a.Name, a.Specs.ScreenSize
		default:
			return c.Name, c.Specs.ScreenSize
		}
	} else {
		switch {
		case b.Specs.ScreenSize > c.Specs.ScreenSize:
			return b.Name, b.Specs.ScreenSize
		default:
			return c.Name, c.Specs.ScreenSize
		}
	}
}
