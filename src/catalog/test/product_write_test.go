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
	"net/http/httptest"
	"testing"

	"github.com/aws-containers/retail-store-sample-app/catalog/model"
	"github.com/aws-containers/retail-store-sample-app/catalog/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const seededProductID = "cc789f85-1476-452a-8100-9e74502198e0"

func productBody(id string, name string, price int, tags []string) map[string]interface{} {
	body := map[string]interface{}{
		"name":        name,
		"description": "d",
		"price":       price,
		"tags":        tags,
	}
	if id != "" {
		body["id"] = id
	}
	return body
}

func createProduct(t *testing.T, id string, tags []string) {
	t.Helper()
	writer := makeRequest("POST", "/catalog/products", productBody(id, "Test Widget", 42, tags))
	assert.Equal(t, http.StatusCreated, writer.Code)
}

func getProduct(t *testing.T, id string) (int, model.Product) {
	t.Helper()
	writer := makeRequest("GET", "/catalog/products/"+id, nil)

	var product model.Product
	json.Unmarshal(writer.Body.Bytes(), &product)

	return writer.Code, product
}

func tagNames(product model.Product) []string {
	names := []string{}
	for _, tag := range product.Tags {
		names = append(names, tag.Name)
	}
	return names
}

func TestCreateProduct(t *testing.T) {
	id := uuid.NewString()

	writer := makeRequest("POST", "/catalog/products", productBody(id, "Test Widget", 42, []string{"food"}))
	assert.Equal(t, http.StatusCreated, writer.Code)

	code, product := getProduct(t, id)

	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "Test Widget", product.Name)
	assert.Equal(t, 42, product.Price)
	assert.Equal(t, []string{"food"}, tagNames(product))
}

func TestCreateProductAppearsInList(t *testing.T) {
	id := uuid.NewString()
	createProduct(t, id, []string{"food"})

	writer := makeRequest("GET", "/catalog/products?size=100", nil)
	assert.Equal(t, http.StatusOK, writer.Code)

	var products []model.Product
	json.Unmarshal(writer.Body.Bytes(), &products)

	ids := []string{}
	for _, product := range products {
		ids = append(ids, product.ID)
	}
	assert.Contains(t, ids, id)
}

func TestCreateProductGeneratesID(t *testing.T) {
	writer := makeRequest("POST", "/catalog/products", productBody("", "Test Widget", 42, nil))
	assert.Equal(t, http.StatusCreated, writer.Code)

	var product model.Product
	json.Unmarshal(writer.Body.Bytes(), &product)

	assert.NotEmpty(t, product.ID)
}

func TestCreateProductMissingName(t *testing.T) {
	body := productBody(uuid.NewString(), "", 42, nil)
	delete(body, "name")

	writer := makeRequest("POST", "/catalog/products", body)
	assert.Equal(t, http.StatusBadRequest, writer.Code)

	var response map[string]interface{}
	json.Unmarshal(writer.Body.Bytes(), &response)

	assert.NotEmpty(t, response["message"])
}

func TestCreateProductMissingPrice(t *testing.T) {
	body := productBody(uuid.NewString(), "Test Widget", 42, nil)
	delete(body, "price")

	writer := makeRequest("POST", "/catalog/products", body)
	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestCreateProductUnknownTag(t *testing.T) {
	id := uuid.NewString()

	writer := makeRequest("POST", "/catalog/products", productBody(id, "Test Widget", 42, []string{"no-such-tag"}))
	assert.Equal(t, http.StatusBadRequest, writer.Code)

	code, _ := getProduct(t, id)
	assert.Equal(t, http.StatusNotFound, code)
}

func TestCreateProductDuplicateID(t *testing.T) {
	id := uuid.NewString()
	createProduct(t, id, nil)

	writer := makeRequest("POST", "/catalog/products", productBody(id, "Test Widget", 42, nil))
	assert.Equal(t, http.StatusConflict, writer.Code)
}

func TestUpdateProduct(t *testing.T) {
	id := uuid.NewString()
	createProduct(t, id, []string{"food"})

	writer := makeRequest("PUT", "/catalog/products/"+id, productBody("", "Renamed", 99, []string{"clothing", "vehicles"}))
	assert.Equal(t, http.StatusOK, writer.Code)

	code, product := getProduct(t, id)

	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "Renamed", product.Name)
	assert.Equal(t, "d", product.Description)
	assert.Equal(t, 99, product.Price)
	assert.ElementsMatch(t, []string{"clothing", "vehicles"}, tagNames(product))
}

func TestUpdateProductClearsTags(t *testing.T) {
	id := uuid.NewString()
	createProduct(t, id, []string{"food", "clothing"})

	writer := makeRequest("PUT", "/catalog/products/"+id, productBody("", "Test Widget", 42, []string{}))
	assert.Equal(t, http.StatusOK, writer.Code)

	code, product := getProduct(t, id)

	assert.Equal(t, http.StatusOK, code)
	assert.Len(t, product.Tags, 0)
}

func TestUpdateProductUnknown(t *testing.T) {
	writer := makeRequest("PUT", "/catalog/products/"+uuid.NewString(), productBody("", "Renamed", 99, nil))
	assert.Equal(t, http.StatusNotFound, writer.Code)
}

func TestUpdateProductMissingName(t *testing.T) {
	id := uuid.NewString()
	createProduct(t, id, nil)

	body := productBody("", "", 99, nil)
	delete(body, "name")

	writer := makeRequest("PUT", "/catalog/products/"+id, body)
	assert.Equal(t, http.StatusBadRequest, writer.Code)

	_, product := getProduct(t, id)
	assert.Equal(t, "Test Widget", product.Name)
}

func TestUpdateProductUnknownTag(t *testing.T) {
	id := uuid.NewString()
	createProduct(t, id, []string{"food"})

	writer := makeRequest("PUT", "/catalog/products/"+id, productBody("", "Renamed", 99, []string{"no-such-tag"}))
	assert.Equal(t, http.StatusBadRequest, writer.Code)

	_, product := getProduct(t, id)
	assert.Equal(t, "Test Widget", product.Name)
	assert.Equal(t, 42, product.Price)
	assert.Equal(t, []string{"food"}, tagNames(product))
}

func TestProductChangesSurviveRestart(t *testing.T) {
	id := uuid.NewString()
	createProduct(t, id, []string{"food"})

	_, original := getProduct(t, seededProductID)
	originalTags := tagNames(original)

	updateSeeded := func(price int) *httptest.ResponseRecorder {
		return makeRequest("PUT", "/catalog/products/"+seededProductID, map[string]interface{}{
			"name":        original.Name,
			"description": original.Description,
			"price":       price,
			"tags":        originalTags,
		})
	}
	t.Cleanup(func() { updateSeeded(original.Price) })

	assert.Equal(t, http.StatusOK, updateSeeded(1234).Code)

	restarted, err := repository.NewRepository(dbConfig)
	assert.NoError(t, err)

	created, err := restarted.GetProduct(id, context.Background())
	assert.NoError(t, err)
	assert.Equal(t, id, created.ID)

	seeded, err := restarted.GetProduct(seededProductID, context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1234, seeded.Price)
}
