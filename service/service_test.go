package service

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
)

func TestEndpointHealth(t *testing.T) {
	_, api := humatest.New(t)
	setupAPI(api)

	resp := api.Get("/health")
	if resp.Code != http.StatusOK {
		t.Errorf("Unexpected response code: %v. Expecting: %v", resp.Code, http.StatusOK)
	}
}

func TestEndpointList(t *testing.T) {

	// Save original and restore after test
	original := ListItems
	defer func() { ListItems = original }()

	// Mock CompareItems
	mockItems := []string{"one", "two", "three"}
	ListItems = func(ctx context.Context) ([]string, error) {
		return mockItems, nil
	}

	_, api := humatest.New(t)
	setupAPI(api)

	resp := api.Get("/list")
	if resp.Code != http.StatusOK {
		t.Fatalf("Unexpected response code: %v. Expecting: %v", resp.Code, http.StatusOK)
	}

	// Parse response
	var listResp listResponse
	err := json.Unmarshal(resp.Body.Bytes(), &listResp.Body)
	if err != nil {
		t.Errorf("response body: %s", resp.Body.String())
		t.Fatalf("failed to unmarshal response body: %v", err)
	}

	if slices.Compare(listResp.Body, mockItems) != 0 {
		t.Errorf("response body doesnt match expected. Got: %v, expected: %v", listResp.Body, mockItems)
	}
}

func TestEndpointCompare(t *testing.T) {
	// Save original and restore after test
	original := CompareItems
	defer func() { CompareItems = original }()

	mockSummary := &ComparisonSummary{
		Winner:     "MacBook Pro",
		Price:      "Dell XPS",
		Rating:     "MacBook Pro",
		RAM:        "MacBook Pro",
		Storage:    "MacBook Pro",
		ScreenSize: "MacBook Pro",
	}
	mockItems := []Item{
		{Name: "MacBook Pro", Price: "89999.00", Brand: "Apple", Rating: 5, Specs: Specs{CPU: "M3", RAM: 16, Storage: 512, ScreenSize: 14.2}},
		{Name: "Dell XPS", Price: "45999.00", Brand: "Dell", Rating: 4, Specs: Specs{CPU: "Intel i7", RAM: 16, Storage: 512, ScreenSize: 13.3}},
	}
	// Mock CompareItems
	CompareItems = func(ctx context.Context, s []string) (*ComparisonSummary, []Item, error) {
		return mockSummary, mockItems, nil
	}

	_, api := humatest.New(t)
	setupAPI(api)

	// Setup request body
	reqBody := compareRequest{}
	reqBody.Body.Items = []string{"MacBook Pro", "Dell XPS"}

	// Make request
	resp := api.Get("/compare", reqBody.Body)

	if resp.Code != http.StatusOK {
		t.Errorf("expected status code %d, got %d", http.StatusOK, resp.Code)
	}

	// Parse response
	var compareResp compareResponse
	err := json.Unmarshal(resp.Body.Bytes(), &compareResp.Body)
	if err != nil {
		t.Logf("response body: %s", resp.Body.String())
		t.Fatalf("failed to unmarshal response body: %v", err)
	}

	expectedResp := compareResponse{}
	expectedResp.Body.Items = mockItems
	expectedResp.Body.Summary = *mockSummary

	// Validate response
	if !reflect.DeepEqual(compareResp, expectedResp) {
		t.Errorf("unexpected response, \ngot: %v,\nexpected %v", compareResp, expectedResp)
	}
}
