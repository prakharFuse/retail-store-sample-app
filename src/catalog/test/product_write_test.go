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
	"sort"
	"testing"

	"github.com/aws-containers/retail-store-sample-app/catalog/httputil"
	"github.com/aws-containers/retail-store-sample-app/catalog/model"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func tagNames(product model.Product) []string {
	names := []string{}
	for _, tag := range product.Tags {
		names = append(names, tag.Name)
	}
	sort.Strings(names)
	return names
}

func decodeProduct(t *testing.T, body []byte) model.Product {
	var product model.Product
	assert.NoError(t, json.Unmarshal(body, &product))
	return product
}

func decodeError(t *testing.T, body []byte) httputil.HTTPError {
	var response httputil.HTTPError
	assert.NoError(t, json.Unmarshal(body, &response))
	return response
}

func getProduct(t *testing.T, id string) model.Product {
	writer := makeRequest("GET", "/catalog/product/"+id, nil)
	assert.Equal(t, http.StatusOK, writer.Code)
	return decodeProduct(t, writer.Body.Bytes())
}

func createProductForUpdate(t *testing.T, id string) {
	writer := makeRequest("POST", "/catalog/products", map[string]any{
		"id":          id,
		"name":        "Original",
		"description": "Original description",
		"price":       100,
		"tags":        []string{"accessories"},
	})
	assert.Equal(t, http.StatusCreated, writer.Code)
}

func TestCreateProduct(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]any{
		"id":          "rs5-create-1",
		"name":        "Test Gadget",
		"description": "A test gadget",
		"price":       120,
		"tags":        []string{"accessories", "clothing"},
	})

	assert.Equal(t, http.StatusCreated, writer.Code)

	created := decodeProduct(t, writer.Body.Bytes())
	assert.Equal(t, "rs5-create-1", created.ID)
	assert.Equal(t, "Test Gadget", created.Name)
	assert.Equal(t, "A test gadget", created.Description)
	assert.Equal(t, 120, created.Price)
	assert.Equal(t, []string{"accessories", "clothing"}, tagNames(created))

	stored := getProduct(t, "rs5-create-1")
	assert.Equal(t, "Test Gadget", stored.Name)
	assert.Equal(t, "A test gadget", stored.Description)
	assert.Equal(t, 120, stored.Price)
	assert.Equal(t, []string{"accessories", "clothing"}, tagNames(stored))
}

func TestCreateProductGeneratedID(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]any{
		"name":  "Generated ID Gadget",
		"price": 10,
	})

	assert.Equal(t, http.StatusCreated, writer.Code)

	created := decodeProduct(t, writer.Body.Bytes())
	_, err := uuid.Parse(created.ID)
	assert.NoError(t, err)

	stored := getProduct(t, created.ID)
	assert.Equal(t, "Generated ID Gadget", stored.Name)
}

func TestCreateProductDuplicateID(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]any{
		"id":    "cc789f85-1476-452a-8100-9e74502198e0",
		"name":  "Impostor",
		"price": 1,
	})

	assert.Equal(t, http.StatusConflict, writer.Code)
	assert.Equal(t, "product already exists", decodeError(t, writer.Body.Bytes()).Message)

	stored := getProduct(t, "cc789f85-1476-452a-8100-9e74502198e0")
	assert.Equal(t, "Temporal Tickstopper", stored.Name)
}

func TestCreateProductMissingName(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]any{
		"id":    "rs5-create-noname",
		"price": 10,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "name is required", decodeError(t, writer.Body.Bytes()).Message)
}

func TestCreateProductMissingPrice(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]any{
		"id":   "rs5-create-noprice",
		"name": "No Price",
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "price is required", decodeError(t, writer.Body.Bytes()).Message)
}

func TestCreateProductNegativePrice(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]any{
		"id":    "rs5-create-negprice",
		"name":  "Negative Price",
		"price": -1,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "price must not be negative", decodeError(t, writer.Body.Bytes()).Message)
}

func TestCreateProductUnknownTag(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]any{
		"id":    "rs5-create-badtag",
		"name":  "Bad Tag",
		"price": 10,
		"tags":  []string{"nope"},
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "unknown tags: nope", decodeError(t, writer.Body.Bytes()).Message)
}

func TestCreateProductInvalidID(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", map[string]any{
		"id":    "bad id!",
		"name":  "Bad ID",
		"price": 10,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t,
		"id must be 1-64 characters of letters, digits, '-' or '_'",
		decodeError(t, writer.Body.Bytes()).Message)
}

func TestCreateProductMalformedBody(t *testing.T) {
	writer := makeRawRequest("POST", "/catalog/products", "{bad")

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, http.StatusBadRequest, decodeError(t, writer.Body.Bytes()).Code)
}

func TestUpdateProduct(t *testing.T) {
	createProductForUpdate(t, "rs5-update-1")

	writer := makeRequest("PUT", "/catalog/products/rs5-update-1", map[string]any{
		"name":        "Renamed",
		"description": "",
		"price":       0,
		"tags":        []string{"food"},
	})

	assert.Equal(t, http.StatusOK, writer.Code)

	stored := getProduct(t, "rs5-update-1")
	assert.Equal(t, "Renamed", stored.Name)
	assert.Equal(t, "", stored.Description)
	assert.Equal(t, 0, stored.Price)
	assert.Equal(t, []string{"food"}, tagNames(stored))
}

func TestUpdateProductEmptyTagsClears(t *testing.T) {
	createProductForUpdate(t, "rs5-update-2")

	writer := makeRequest("PUT", "/catalog/products/rs5-update-2", map[string]any{
		"name":  "Cleared",
		"price": 100,
		"tags":  []string{},
	})

	assert.Equal(t, http.StatusOK, writer.Code)
	assert.Len(t, getProduct(t, "rs5-update-2").Tags, 0)
}

func TestUpdateProductOmittedTagsClears(t *testing.T) {
	createProductForUpdate(t, "rs5-update-3")

	writer := makeRequest("PUT", "/catalog/products/rs5-update-3", map[string]any{
		"name":  "Cleared",
		"price": 100,
	})

	assert.Equal(t, http.StatusOK, writer.Code)
	assert.Len(t, getProduct(t, "rs5-update-3").Tags, 0)
}

func TestUpdateProductMissing(t *testing.T) {
	writer := makeRequest("PUT", "/catalog/products/rs5-does-not-exist", map[string]any{
		"name":  "Ghost",
		"price": 10,
	})

	assert.Equal(t, http.StatusNotFound, writer.Code)
	assert.Equal(t, "product not found", decodeError(t, writer.Body.Bytes()).Message)
}

func TestUpdateProductInvalidLeavesUnchanged(t *testing.T) {
	createProductForUpdate(t, "rs5-update-4")

	writer := makeRequest("PUT", "/catalog/products/rs5-update-4", map[string]any{
		"name":  "",
		"price": 5,
		"tags":  []string{"food"},
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "name is required", decodeError(t, writer.Body.Bytes()).Message)

	stored := getProduct(t, "rs5-update-4")
	assert.Equal(t, "Original", stored.Name)
	assert.Equal(t, 100, stored.Price)
	assert.Equal(t, []string{"accessories"}, tagNames(stored))
}

func TestUpdateProductUnknownTagLeavesUnchanged(t *testing.T) {
	createProductForUpdate(t, "rs5-update-5")

	writer := makeRequest("PUT", "/catalog/products/rs5-update-5", map[string]any{
		"name":  "Changed",
		"price": 5,
		"tags":  []string{"nope"},
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "unknown tags: nope", decodeError(t, writer.Body.Bytes()).Message)

	stored := getProduct(t, "rs5-update-5")
	assert.Equal(t, "Original", stored.Name)
	assert.Equal(t, []string{"accessories"}, tagNames(stored))
}

func TestUpdateProductIDMismatch(t *testing.T) {
	createProductForUpdate(t, "rs5-update-6")

	writer := makeRequest("PUT", "/catalog/products/rs5-update-6", map[string]any{
		"id":    "other",
		"name":  "Changed",
		"price": 5,
	})

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "id in body does not match path", decodeError(t, writer.Body.Bytes()).Message)
	assert.Equal(t, "Original", getProduct(t, "rs5-update-6").Name)
}
