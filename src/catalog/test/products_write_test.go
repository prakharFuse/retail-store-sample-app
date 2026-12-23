// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: MIT-0
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of this
// software and associated documentation files (the "Software"), to deal in the Software
// without restriction, including without limitation the rights to use, copy, modify,
// merge, publish, distribute, sublicense, and/or sell copies of the Software, and to
// permit persons to whom the Software is furnished to do so.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED,
// INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A
// PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT
// HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION
// OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
// SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

package test

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aws-containers/retail-store-sample-app/catalog/config"
	"github.com/aws-containers/retail-store-sample-app/catalog/httputil"
	"github.com/aws-containers/retail-store-sample-app/catalog/model"
	"github.com/aws-containers/retail-store-sample-app/catalog/repository"
)

var (
	clothingTag = model.Tag{Name: "clothing", DisplayName: "Clothing"}
	foodTag     = model.Tag{Name: "food", DisplayName: "Food"}
	vehiclesTag = model.Tag{Name: "vehicles", DisplayName: "Vehicles"}
)

func productBody() map[string]any {
	return map[string]any{
		"name":        "Test Widget",
		"description": "A widget created by a test",
		"price":       42,
		"tags":        []string{"food", "clothing"},
	}
}

func createProduct(t *testing.T, body map[string]any) model.Product {
	t.Helper()

	writer := makeRequest("POST", "/catalog/products", body)
	require.Equal(t, http.StatusCreated, writer.Code, writer.Body.String())

	var product model.Product
	require.NoError(t, json.Unmarshal(writer.Body.Bytes(), &product))
	require.NotEmpty(t, product.ID)

	return product
}

func getProduct(t *testing.T, id string) model.Product {
	t.Helper()

	writer := makeRequest("GET", "/catalog/products/"+id, nil)
	require.Equal(t, http.StatusOK, writer.Code, writer.Body.String())

	var product model.Product
	require.NoError(t, json.Unmarshal(writer.Body.Bytes(), &product))

	return product
}

func errorResponse(t *testing.T, body []byte) httputil.HTTPError {
	t.Helper()

	var response httputil.HTTPError
	require.NoError(t, json.Unmarshal(body, &response))

	return response
}

func TestCreateProduct(t *testing.T) {
	created := createProduct(t, productBody())

	product := getProduct(t, created.ID)

	assert.Equal(t, created.ID, product.ID)
	assert.Equal(t, "Test Widget", product.Name)
	assert.Equal(t, "A widget created by a test", product.Description)
	assert.Equal(t, 42, product.Price)
	assert.ElementsMatch(t, []model.Tag{clothingTag, foodTag}, product.Tags)
}

func TestCreateProductIsListed(t *testing.T) {
	created := createProduct(t, productBody())

	writer := makeRequest("GET", "/catalog/products?size=100", nil)
	require.Equal(t, http.StatusOK, writer.Code)

	var products []model.Product
	require.NoError(t, json.Unmarshal(writer.Body.Bytes(), &products))

	ids := []string{}
	for _, product := range products {
		ids = append(ids, product.ID)
	}
	assert.Contains(t, ids, created.ID)
}

func TestCreateProductWithZeroPriceAndNoTags(t *testing.T) {
	body := productBody()
	body["price"] = 0
	body["tags"] = []string{}

	created := createProduct(t, body)
	assert.Equal(t, 0, created.Price)
	assert.Equal(t, []model.Tag{}, created.Tags)

	product := getProduct(t, created.ID)
	assert.Equal(t, 0, product.Price)
	assert.Equal(t, []model.Tag{}, product.Tags)
}

func TestCreateProductInvalidInput(t *testing.T) {
	cases := []struct {
		name   string
		change func(body map[string]any)
	}{
		{"missing name", func(body map[string]any) { delete(body, "name") }},
		{"missing description", func(body map[string]any) { delete(body, "description") }},
		{"missing price", func(body map[string]any) { delete(body, "price") }},
		{"missing tags", func(body map[string]any) { delete(body, "tags") }},
		{"blank name", func(body map[string]any) { body["name"] = "   " }},
		{"negative price", func(body map[string]any) { body["price"] = -1 }},
		{"unknown tag", func(body map[string]any) { body["tags"] = []string{"no-such-tag"} }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := productBody()
			tc.change(body)

			writer := makeRequest("POST", "/catalog/products", body)

			assert.Equal(t, http.StatusBadRequest, writer.Code)
			response := errorResponse(t, writer.Body.Bytes())
			assert.Equal(t, http.StatusBadRequest, response.Code)
			assert.NotEmpty(t, response.Message)
		})
	}
}

func updateBody() map[string]any {
	return map[string]any{
		"name":        "Updated Widget",
		"description": "A widget updated by a test",
		"price":       99,
		"tags":        []string{"vehicles"},
	}
}

func createFoodProduct(t *testing.T) model.Product {
	t.Helper()

	body := productBody()
	body["tags"] = []string{"food"}

	return createProduct(t, body)
}

func TestUpdateProduct(t *testing.T) {
	created := createFoodProduct(t)

	writer := makeRequest("PUT", "/catalog/products/"+created.ID, updateBody())
	require.Equal(t, http.StatusOK, writer.Code, writer.Body.String())

	expected := model.Product{
		ID:          created.ID,
		Name:        "Updated Widget",
		Description: "A widget updated by a test",
		Price:       99,
		Tags:        []model.Tag{vehiclesTag},
	}

	var response model.Product
	require.NoError(t, json.Unmarshal(writer.Body.Bytes(), &response))
	assert.Equal(t, expected, response)
	assert.Equal(t, expected, getProduct(t, created.ID))
}

func TestUpdateProductClearsTagsAndSetsZeroPrice(t *testing.T) {
	created := createFoodProduct(t)

	body := updateBody()
	body["price"] = 0
	body["tags"] = []string{}

	writer := makeRequest("PUT", "/catalog/products/"+created.ID, body)
	require.Equal(t, http.StatusOK, writer.Code, writer.Body.String())

	product := getProduct(t, created.ID)
	assert.Equal(t, 0, product.Price)
	assert.Equal(t, []model.Tag{}, product.Tags)
}

func TestUpdateProductTwice(t *testing.T) {
	created := createFoodProduct(t)

	for range 2 {
		writer := makeRequest("PUT", "/catalog/products/"+created.ID, updateBody())
		assert.Equal(t, http.StatusOK, writer.Code, writer.Body.String())
	}
}

func TestUpdateProductUnknownID(t *testing.T) {
	writer := makeRequest("PUT", "/catalog/products/missing", updateBody())

	assert.Equal(t, http.StatusNotFound, writer.Code)
	response := errorResponse(t, writer.Body.Bytes())
	assert.Equal(t, httputil.HTTPError{Code: http.StatusNotFound, Message: "product not found"}, response)
}

func TestUpdateProductMissingPrice(t *testing.T) {
	created := createFoodProduct(t)

	body := updateBody()
	delete(body, "price")

	writer := makeRequest("PUT", "/catalog/products/"+created.ID, body)

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	response := errorResponse(t, writer.Body.Bytes())
	assert.Equal(t, http.StatusBadRequest, response.Code)
	assert.NotEmpty(t, response.Message)
}

func TestUpdateProductUnknownTagChangesNothing(t *testing.T) {
	created := createFoodProduct(t)

	body := updateBody()
	body["tags"] = []string{"no-such-tag"}

	writer := makeRequest("PUT", "/catalog/products/"+created.ID, body)

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	response := errorResponse(t, writer.Body.Bytes())
	assert.Equal(t, httputil.HTTPError{Code: http.StatusBadRequest, Message: "unknown tag: no-such-tag"}, response)

	product := getProduct(t, created.ID)
	assert.Equal(t, "Test Widget", product.Name)
	assert.Equal(t, []model.Tag{foodTag}, product.Tags)
}

// Reopening the repository reruns the migration and seeding, as a service restart does
func getProductAfterRestart(t *testing.T, id string) model.Product {
	t.Helper()

	db, err := repository.NewRepository(dbConfig)
	require.NoError(t, err)

	product, err := db.GetProduct(id, context.Background())
	require.NoError(t, err)

	return *product
}

func TestCreatedProductSurvivesRestart(t *testing.T) {
	created := createProduct(t, productBody())

	product := getProductAfterRestart(t, created.ID)

	assert.Equal(t, "Test Widget", product.Name)
	assert.Equal(t, "A widget created by a test", product.Description)
	assert.Equal(t, 42, product.Price)
	assert.ElementsMatch(t, []model.Tag{clothingTag, foodTag}, product.Tags)
}

func TestUpdatedSeededProductSurvivesRestart(t *testing.T) {
	id := "d27cf49f-b689-4a75-a249-d373e0330bb5"

	writer := makeRequest("PUT", "/catalog/products/"+id, updateBody())
	require.Equal(t, http.StatusOK, writer.Code, writer.Body.String())

	product := getProductAfterRestart(t, id)

	assert.Equal(t, model.Product{
		ID:          id,
		Name:        "Updated Widget",
		Description: "A widget updated by a test",
		Price:       99,
		Tags:        []model.Tag{vehiclesTag},
	}, product)
}

func inMemoryRepository(t *testing.T) repository.CatalogRepository {
	t.Helper()

	db, err := repository.NewRepository(config.DatabaseConfiguration{Type: "in-memory"})
	require.NoError(t, err)

	return db
}

func TestInMemoryConcurrentReadsAndWrites(t *testing.T) {
	db := inMemoryRepository(t)
	update := model.Product{
		ID:          "1ca35e86-4b4c-4124-b6b5-076ba4134d0d",
		Name:        "Concurrent Widget",
		Description: "A widget updated while others read",
		Price:       5,
	}

	errs := make(chan error, 20*50)
	var wg sync.WaitGroup
	for worker := range 20 {
		wg.Go(func() {
			for range 50 {
				var err error
				if worker < 5 {
					_, err = db.UpdateProduct(update, []string{"vehicles"}, context.Background())
				} else {
					_, err = db.GetProducts(nil, "", 1, 10, context.Background())
				}
				if err != nil {
					errs <- err
				}
			}
		})
	}
	wg.Wait()
	close(errs)

	failures := []error{}
	for err := range errs {
		failures = append(failures, err)
	}
	assert.Empty(t, failures)
}

func TestInMemoryUpdateIgnoresCancelledRequest(t *testing.T) {
	db := inMemoryRepository(t)
	id := "1ca35e86-4b4c-4124-b6b5-076ba4134d0d"

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := db.UpdateProduct(model.Product{
		ID:          id,
		Name:        "Cancelled Widget",
		Description: "A widget updated after its request was cancelled",
		Price:       7,
	}, []string{"food"}, ctx)
	require.NoError(t, err)

	product, err := db.GetProduct(id, context.Background())
	require.NoError(t, err)
	assert.Equal(t, model.Product{
		ID:          id,
		Name:        "Cancelled Widget",
		Description: "A widget updated after its request was cancelled",
		Price:       7,
		Tags:        []model.Tag{foodTag},
	}, *product)
}
