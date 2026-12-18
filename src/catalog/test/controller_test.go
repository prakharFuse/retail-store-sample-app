package test

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/aws-containers/retail-store-sample-app/catalog/httputil"
	"github.com/aws-containers/retail-store-sample-app/catalog/model"
	"github.com/aws-containers/retail-store-sample-app/catalog/repository"
)

func TestCatalogList(t *testing.T) {
	writer := makeRequest("GET", "/catalog", nil)

	assert.Equal(t, http.StatusOK, writer.Code)

	var response []model.Product
	json.Unmarshal(writer.Body.Bytes(), &response)

	assert.Equal(t, 10, len(response))
}

func TestCatalogProduct(t *testing.T) {
	writer := makeRequest("GET", "/catalog/product/cc789f85-1476-452a-8100-9e74502198e0", nil)

	assert.Equal(t, http.StatusOK, writer.Code)

	var response model.Product
	json.Unmarshal(writer.Body.Bytes(), &response)

	assert.Equal(t, "Temporal Tickstopper", response.Name)
}

func TestCatalogProductMissing(t *testing.T) {
	writer := makeRequest("GET", "/catalog/product/missing", nil)

	assert.Equal(t, http.StatusNotFound, writer.Code)
}

func tagNames(product model.Product) []string {
	names := []string{}
	for _, tag := range product.Tags {
		names = append(names, tag.Name)
	}
	sort.Strings(names)
	return names
}

func getProduct(t *testing.T, id string) model.Product {
	writer := makeRequest("GET", "/catalog/products/"+id, nil)
	assert.Equal(t, http.StatusOK, writer.Code)

	var product model.Product
	json.Unmarshal(writer.Body.Bytes(), &product)
	return product
}

func errorMessage(t *testing.T, body []byte) string {
	var response httputil.HTTPError
	assert.NoError(t, json.Unmarshal(body, &response))
	return response.Message
}

func createTestProduct(t *testing.T, tags []string) string {
	id := uuid.New().String()
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":          id,
		"name":        "Update Target",
		"description": "d",
		"price":       10,
		"tags":        tags,
	})
	assert.Equal(t, http.StatusCreated, writer.Code)
	return id
}

func TestCreateProduct(t *testing.T) {
	id := uuid.New().String()

	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":          id,
		"name":        "Test Widget",
		"description": "d",
		"price":       42,
		"tags":        []string{"food", "vehicles"},
	})

	assert.Equal(t, http.StatusCreated, writer.Code)

	product := getProduct(t, id)
	assert.Equal(t, "Test Widget", product.Name)
	assert.Equal(t, 42, product.Price)
	assert.Equal(t, []string{"food", "vehicles"}, tagNames(product))

	listWriter := makeRequest("GET", "/catalog/products?size=100", nil)
	assert.Equal(t, http.StatusOK, listWriter.Code)

	var products []model.Product
	json.Unmarshal(listWriter.Body.Bytes(), &products)

	found := false
	for _, p := range products {
		if p.ID == id {
			found = true
		}
	}
	assert.True(t, found)
}

func TestCreateProductGeneratesId(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"name":  "Generated Id Widget",
		"price": 5,
	})

	assert.Equal(t, http.StatusCreated, writer.Code)

	var product model.Product
	json.Unmarshal(writer.Body.Bytes(), &product)
	assert.Equal(t, 36, len(product.ID))
}

func TestCreateProductMissingName(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"name":  "",
		"price": 5,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "invalid product: name is required", errorMessage(t, writer.Body.Bytes()))
}

func TestCreateProductMissingPrice(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"name": "No Price",
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestCreateProductUnknownTag(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"name":  "Unknown Tag",
		"price": 5,
		"tags":  []string{"nope"},
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "unknown tag: nope", errorMessage(t, writer.Body.Bytes()))
}

func TestCreateProductDuplicateId(t *testing.T) {
	body := map[string]interface{}{
		"id":    uuid.New().String(),
		"name":  "Duplicate",
		"price": 5,
	}

	first := makeRequest("POST", "/catalog/products", body)
	assert.Equal(t, http.StatusCreated, first.Code)

	second := makeRequest("POST", "/catalog/products", body)
	assert.Equal(t, http.StatusConflict, second.Code)
}

func TestCreateProductMalformedJson(t *testing.T) {
	writer := makeRawRequest("POST", "/catalog/products", `{"name":`)

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestUpdateProduct(t *testing.T) {
	id := createTestProduct(t, []string{"food"})

	writer := makeRequest("PUT", "/catalog/products/"+id, map[string]interface{}{
		"name":  "Renamed",
		"price": 7,
		"tags":  []string{"clothing", "accessories"},
	})

	assert.Equal(t, http.StatusOK, writer.Code)

	product := getProduct(t, id)
	assert.Equal(t, "Renamed", product.Name)
	assert.Equal(t, 7, product.Price)
	assert.Equal(t, []string{"accessories", "clothing"}, tagNames(product))
}

func TestUpdateProductClearsTags(t *testing.T) {
	id := createTestProduct(t, []string{"food", "vehicles"})

	writer := makeRequest("PUT", "/catalog/products/"+id, map[string]interface{}{
		"name":  "No Tags",
		"price": 10,
		"tags":  []string{},
	})

	assert.Equal(t, http.StatusOK, writer.Code)
	assert.Equal(t, 0, len(getProduct(t, id).Tags))
}

func TestUpdateProductNotFound(t *testing.T) {
	writer := makeRequest("PUT", "/catalog/products/does-not-exist", map[string]interface{}{
		"name":  "Ghost",
		"price": 1,
	})

	assert.Equal(t, http.StatusNotFound, writer.Code)
	assert.Equal(t, "product not found", errorMessage(t, writer.Body.Bytes()))
}

func TestUpdateProductInvalid(t *testing.T) {
	id := createTestProduct(t, nil)

	writer := makeRequest("PUT", "/catalog/products/"+id, map[string]interface{}{
		"name":  "",
		"price": 10,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestUpdateSeededProductSurvivesRestart(t *testing.T) {
	id := "87e89b11-d319-446d-b9be-50adcca5224a"

	writer := makeRequest("PUT", "/catalog/products/"+id, map[string]interface{}{
		"name":  "Parasol v2",
		"price": 125,
		"tags":  []string{"accessories"},
	})
	assert.Equal(t, http.StatusOK, writer.Code)

	restarted, err := repository.NewRepository(dbConfig)
	assert.NoError(t, err)

	product, err := restarted.GetProduct(id, context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "Parasol v2", product.Name)
	assert.Equal(t, []string{"accessories"}, tagNames(*product))
}
