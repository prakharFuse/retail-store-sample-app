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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aws-containers/retail-store-sample-app/catalog/httputil"
	"github.com/aws-containers/retail-store-sample-app/catalog/model"
)

var (
	clothingTag = model.Tag{Name: "clothing", DisplayName: "Clothing"}
	foodTag     = model.Tag{Name: "food", DisplayName: "Food"}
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
