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

package api

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/aws-containers/retail-store-sample-app/catalog/model"
	"github.com/aws-containers/retail-store-sample-app/catalog/repository"
	"github.com/google/uuid"
)

var productIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// ValidationError describes invalid input supplied by the caller.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func validateProductRequest(req model.ProductRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return &ValidationError{Message: "name is required"}
	}
	if req.Price == nil {
		return &ValidationError{Message: "price is required"}
	}
	if *req.Price < 0 {
		return &ValidationError{Message: "price must not be negative"}
	}
	return nil
}

// CatalogAPI type
type CatalogAPI struct {
	repository       repository.CatalogRepository
	searchRepository repository.SearchRepository
}

func (a *CatalogAPI) GetProducts(tags []string, order string, pageNum, pageSize int, ctx context.Context) ([]model.Product, error) {
	products, err := a.repository.GetProducts(tags, order, pageNum, pageSize, ctx)
	if err != nil {
		return nil, err
	}
	return products, nil
}

func (a *CatalogAPI) GetProduct(id string, ctx context.Context) (*model.Product, error) {
	return a.repository.GetProduct(id, ctx)
}

func (a *CatalogAPI) GetTags(ctx context.Context) ([]model.Tag, error) {
	return a.repository.GetTags(ctx)
}

func (a *CatalogAPI) GetSize(tags []string, ctx context.Context) (int, error) {
	return a.repository.CountProducts(tags, ctx)
}

func (a *CatalogAPI) resolveTags(names []string, ctx context.Context) ([]model.Tag, error) {
	seen := map[string]bool{}
	unique := []string{}
	for _, name := range names {
		if !seen[name] {
			seen[name] = true
			unique = append(unique, name)
		}
	}

	found, err := a.repository.GetTagsByName(unique, ctx)
	if err != nil {
		return nil, err
	}

	byName := map[string]model.Tag{}
	for _, tag := range found {
		byName[tag.Name] = tag
	}

	tags := []model.Tag{}
	missing := []string{}
	for _, name := range unique {
		if tag, ok := byName[name]; ok {
			tags = append(tags, tag)
		} else {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, &ValidationError{Message: "unknown tags: " + strings.Join(missing, ", ")}
	}

	return tags, nil
}

func (a *CatalogAPI) CreateProduct(req model.ProductRequest, ctx context.Context) (*model.Product, error) {
	if err := validateProductRequest(req); err != nil {
		return nil, err
	}

	id := req.ID
	if id == "" {
		id = uuid.NewString()
	} else if !productIDPattern.MatchString(id) {
		return nil, &ValidationError{Message: "id must be 1-64 characters of letters, digits, '-' or '_'"}
	}

	tags, err := a.resolveTags(req.Tags, ctx)
	if err != nil {
		return nil, err
	}

	err = a.repository.CreateProduct(&model.Product{
		ID:          id,
		Name:        strings.TrimSpace(req.Name),
		Description: req.Description,
		Price:       *req.Price,
		Tags:        tags,
	}, ctx)
	if err != nil {
		return nil, err
	}

	return a.repository.GetProduct(id, ctx)
}

func (a *CatalogAPI) UpdateProduct(id string, req model.ProductRequest, ctx context.Context) (*model.Product, error) {
	if req.ID != "" && req.ID != id {
		return nil, &ValidationError{Message: "id in body does not match path"}
	}

	if err := validateProductRequest(req); err != nil {
		return nil, err
	}

	tags, err := a.resolveTags(req.Tags, ctx)
	if err != nil {
		return nil, err
	}

	err = a.repository.UpdateProduct(&model.Product{
		ID:          id,
		Name:        strings.TrimSpace(req.Name),
		Description: req.Description,
		Price:       *req.Price,
		Tags:        tags,
	}, ctx)
	if err != nil {
		return nil, err
	}

	return a.repository.GetProduct(id, ctx)
}

func (a *CatalogAPI) IsSearchEnabled() bool {
	return a.searchRepository != nil
}

func (a *CatalogAPI) SearchProducts(keyword string, page, size int, ctx context.Context) ([]model.Product, error) {
	if a.searchRepository == nil {
		return nil, nil
	}
	return a.searchRepository.SearchProducts(keyword, page, size, ctx)
}

func (a *CatalogAPI) Reindex() error {
	if a.searchRepository == nil {
		return fmt.Errorf("search is not enabled")
	}
	return a.searchRepository.Reindex()
}

// NewCatalogAPI constructor
func NewCatalogAPI(repository repository.CatalogRepository, searchRepository repository.SearchRepository) (*CatalogAPI, error) {
	return &CatalogAPI{
		repository:       repository,
		searchRepository: searchRepository,
	}, nil
}
