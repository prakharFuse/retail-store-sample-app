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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/aws-containers/retail-store-sample-app/catalog/httputil"
	"github.com/aws-containers/retail-store-sample-app/catalog/model"
)

const seedProductID = "cc789f85-1476-452a-8100-9e74502198e0"

func tagNames(product model.Product) []string {
	names := []string{}
	for _, tag := range product.Tags {
		names = append(names, tag.Name)
	}
	return names
}

func decodeProduct(t *testing.T, writer *httptest.ResponseRecorder) model.Product {
	t.Helper()

	var product model.Product
	assert.NoError(t, json.Unmarshal(writer.Body.Bytes(), &product))
	return product
}

func decodeError(t *testing.T, writer *httptest.ResponseRecorder) httputil.HTTPError {
	t.Helper()

	var httpError httputil.HTTPError
	assert.NoError(t, json.Unmarshal(writer.Body.Bytes(), &httpError))
	return httpError
}

func readProduct(id string) *httptest.ResponseRecorder {
	return makeRequest("GET", "/catalog/product/"+id, nil)
}

func createTestProduct(t *testing.T, id string, tags []string) {
	t.Helper()

	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":          id,
		"name":        "Original",
		"description": "Original description",
		"price":       100,
		"tags":        tags,
	})
	assert.Equal(t, http.StatusCreated, writer.Code)
}

func TestCreateProduct(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":          "rs5-create-1",
		"name":        "Test Widget",
		"description": "Desc",
		"price":       1234,
		"tags":        []string{"Clothing", " accessories"},
	})

	assert.Equal(t, http.StatusCreated, writer.Code)
	assert.Equal(t, "/catalog/products/rs5-create-1", writer.Header().Get("Location"))

	created := decodeProduct(t, writer)
	assert.Equal(t, "Test Widget", created.Name)
	assert.Equal(t, 1234, created.Price)
	assert.ElementsMatch(t, []string{"accessories", "clothing"}, tagNames(created))

	read := readProduct("rs5-create-1")
	assert.Equal(t, http.StatusOK, read.Code)

	stored := decodeProduct(t, read)
	assert.Equal(t, "Test Widget", stored.Name)
	assert.Equal(t, 1234, stored.Price)
	assert.ElementsMatch(t, []string{"accessories", "clothing"}, tagNames(stored))
}

func TestCreateProductGeneratesID(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"name":        "Generated",
		"description": "Desc",
		"price":       10,
		"tags":        []string{},
	})

	assert.Equal(t, http.StatusCreated, writer.Code)

	created := decodeProduct(t, writer)
	_, err := uuid.Parse(created.ID)
	assert.NoError(t, err)

	assert.Equal(t, http.StatusOK, readProduct(created.ID).Code)
}

func TestCreateProductDuplicateID(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":    seedProductID,
		"name":  "Duplicate",
		"price": 1,
	})

	assert.Equal(t, http.StatusConflict, writer.Code)
	assert.Equal(t, "product already exists: "+seedProductID, decodeError(t, writer).Message)
}

func TestCreateProductMissingName(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":    "rs5-create-noname",
		"price": 1,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "name is required", decodeError(t, writer).Message)
}

func TestCreateProductMissingPrice(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":   "rs5-create-noprice",
		"name": "No Price",
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "price is required", decodeError(t, writer).Message)
}

func TestCreateProductNegativePrice(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":    "rs5-create-negprice",
		"name":  "Negative",
		"price": -1,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "price must be zero or greater", decodeError(t, writer).Message)
}

func TestCreateProductInvalidID(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":    "a/b",
		"name":  "Bad ID",
		"price": 1,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestCreateProductUnknownTag(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]interface{}{
		"id":    "rs5-create-badtag",
		"name":  "Bad Tag",
		"price": 1,
		"tags":  []string{"nonexistent"},
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "unknown tag: nonexistent", decodeError(t, writer).Message)

	assert.Equal(t, http.StatusNotFound, readProduct("rs5-create-badtag").Code)
}

func TestCreateProductMalformedJSON(t *testing.T) {
	writer := makeRawRequest("POST", "/catalog/products", []byte(`{"name":`))

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestUpdateProduct(t *testing.T) {
	createTestProduct(t, "rs5-update-1", []string{"clothing"})

	writer := makeRequest("PUT", "/catalog/products/rs5-update-1", map[string]interface{}{
		"name":        "Renamed",
		"description": "",
		"price":       0,
		"tags":        []string{"food", "vehicles"},
	})

	assert.Equal(t, http.StatusOK, writer.Code)

	updated := decodeProduct(t, writer)
	assert.Equal(t, "Renamed", updated.Name)
	assert.Equal(t, 0, updated.Price)
	assert.Equal(t, "", updated.Description)
	assert.ElementsMatch(t, []string{"food", "vehicles"}, tagNames(updated))

	stored := decodeProduct(t, readProduct("rs5-update-1"))
	assert.Equal(t, "Renamed", stored.Name)
	assert.Equal(t, 0, stored.Price)
	assert.Equal(t, "", stored.Description)
	assert.ElementsMatch(t, []string{"food", "vehicles"}, tagNames(stored))
}

func TestUpdateProductClearTags(t *testing.T) {
	createTestProduct(t, "rs5-update-cleartags", []string{"clothing", "food"})

	writer := makeRequest("PUT", "/catalog/products/rs5-update-cleartags", map[string]interface{}{
		"name":  "Original",
		"price": 100,
		"tags":  []string{},
	})

	assert.Equal(t, http.StatusOK, writer.Code)
	assert.Len(t, decodeProduct(t, writer).Tags, 0)
	assert.Len(t, decodeProduct(t, readProduct("rs5-update-cleartags")).Tags, 0)
}

func TestUpdateProductMissingTags(t *testing.T) {
	createTestProduct(t, "rs5-update-notags", []string{"clothing"})

	writer := makeRequest("PUT", "/catalog/products/rs5-update-notags", map[string]interface{}{
		"name":  "Original",
		"price": 100,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "tags is required; send [] to remove all tags", decodeError(t, writer).Message)
}

func TestUpdateProductNotFound(t *testing.T) {
	writer := makeRequest("PUT", "/catalog/products/rs5-missing", map[string]interface{}{
		"name":  "Missing",
		"price": 1,
		"tags":  []string{},
	})

	assert.Equal(t, http.StatusNotFound, writer.Code)
	assert.Equal(t, "product not found: rs5-missing", decodeError(t, writer).Message)
}

func TestUpdateProductIDMismatch(t *testing.T) {
	createTestProduct(t, "rs5-update-mismatch", []string{})

	writer := makeRequest("PUT", "/catalog/products/rs5-update-mismatch", map[string]interface{}{
		"id":    "other",
		"name":  "Original",
		"price": 100,
		"tags":  []string{},
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "id in body does not match path", decodeError(t, writer).Message)
}

func TestUpdateProductUnknownTag(t *testing.T) {
	createTestProduct(t, "rs5-update-badtag", []string{"clothing"})

	writer := makeRequest("PUT", "/catalog/products/rs5-update-badtag", map[string]interface{}{
		"name":  "Changed",
		"price": 100,
		"tags":  []string{"nonexistent"},
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)

	stored := decodeProduct(t, readProduct("rs5-update-badtag"))
	assert.Equal(t, "Original", stored.Name)
	assert.Equal(t, []string{"clothing"}, tagNames(stored))
}

func TestUpdateSeedProductSurvivesReseed(t *testing.T) {
	const id = "87e89b11-d319-446d-b9be-50adcca5224a"

	writer := makeRequest("PUT", "/catalog/products/"+id, map[string]interface{}{
		"name":        "Seed Edited",
		"description": "Edited",
		"price":       999,
		"tags":        []string{"accessories"},
	})

	assert.Equal(t, http.StatusOK, writer.Code)

	stored := decodeProduct(t, readProduct(id))
	assert.Equal(t, 999, stored.Price)
	assert.Equal(t, []string{"accessories"}, tagNames(stored))
}
