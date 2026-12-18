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
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/aws-containers/retail-store-sample-app/catalog/httputil"
	"github.com/aws-containers/retail-store-sample-app/catalog/model"
)

func productBody(id, name string, price int, tags string) string {
	idField := ""
	if id != "" {
		idField = fmt.Sprintf(`"id":%q,`, id)
	}
	return fmt.Sprintf(`{%s"name":%q,"description":"d","price":%d,"tags":%s}`, idField, name, price, tags)
}

func decodeProduct(t *testing.T, body []byte) model.Product {
	var product model.Product
	assert.NoError(t, json.Unmarshal(body, &product))
	return product
}

func decodeError(t *testing.T, body []byte) httputil.HTTPError {
	var e httputil.HTTPError
	assert.NoError(t, json.Unmarshal(body, &e))
	return e
}

func TestCreateProduct(t *testing.T) {
	r := router()
	id := uuid.NewString()

	writer := doRequest(r, "POST", "/catalog/products", productBody(id, "Test Widget", 42, `["accessories"]`))

	assert.Equal(t, http.StatusCreated, writer.Code)
	created := decodeProduct(t, writer.Body.Bytes())
	assert.Equal(t, id, created.ID)
	assert.Equal(t, "Test Widget", created.Name)
	assert.Equal(t, "d", created.Description)
	assert.Equal(t, 42, created.Price)
	assert.Equal(t, []model.Tag{{Name: "accessories", DisplayName: "Accessories"}}, created.Tags)

	writer = doRequest(r, "GET", "/catalog/products/"+id, "")
	assert.Equal(t, http.StatusOK, writer.Code)
	assert.Equal(t, created, decodeProduct(t, writer.Body.Bytes()))

	writer = doRequest(r, "GET", "/catalog/products?size=100", "")
	assert.Equal(t, http.StatusOK, writer.Code)
	var products []model.Product
	assert.NoError(t, json.Unmarshal(writer.Body.Bytes(), &products))
	ids := []string{}
	for _, p := range products {
		ids = append(ids, p.ID)
	}
	assert.Contains(t, ids, id)
}

func TestCreateProductGeneratesID(t *testing.T) {
	writer := doRequest(router(), "POST", "/catalog/products", productBody("", "Generated", 1, `[]`))

	assert.Equal(t, http.StatusCreated, writer.Code)
	assert.Equal(t, 36, len(decodeProduct(t, writer.Body.Bytes()).ID))
}

func TestCreateProductMissingName(t *testing.T) {
	writer := doRequest(router(), "POST", "/catalog/products", `{"price":1}`)

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestCreateProductBlankName(t *testing.T) {
	writer := doRequest(router(), "POST", "/catalog/products", productBody(uuid.NewString(), "   ", 1, `[]`))

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "name is required", decodeError(t, writer.Body.Bytes()).Message)
}

func TestCreateProductMissingPrice(t *testing.T) {
	writer := doRequest(router(), "POST", "/catalog/products", `{"name":"No Price"}`)

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestCreateProductNegativePrice(t *testing.T) {
	writer := doRequest(router(), "POST", "/catalog/products", productBody(uuid.NewString(), "Negative", -1, `[]`))

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestCreateProductUnknownTag(t *testing.T) {
	writer := doRequest(router(), "POST", "/catalog/products", productBody(uuid.NewString(), "Bad Tag", 1, `["nosuchtag"]`))

	assert.Equal(t, http.StatusBadRequest, writer.Code)
	assert.Equal(t, "unknown tag: nosuchtag", decodeError(t, writer.Body.Bytes()).Message)
}

func TestCreateProductInvalidID(t *testing.T) {
	writer := doRequest(router(), "POST", "/catalog/products", productBody("a/b", "Bad ID", 1, `[]`))

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestCreateProductMalformedJSON(t *testing.T) {
	writer := doRequest(router(), "POST", "/catalog/products", `{"name":`)

	assert.Equal(t, http.StatusBadRequest, writer.Code)
}

func TestCreateProductDuplicateID(t *testing.T) {
	r := router()
	body := productBody(uuid.NewString(), "Duplicate", 1, `[]`)

	first := doRequest(r, "POST", "/catalog/products", body)
	second := doRequest(r, "POST", "/catalog/products", body)

	assert.Equal(t, http.StatusCreated, first.Code)
	assert.Equal(t, http.StatusConflict, second.Code)
}
