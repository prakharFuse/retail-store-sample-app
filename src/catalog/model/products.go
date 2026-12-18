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

package model

import (
	"errors"
	"regexp"
	"strings"
)

var productIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

type Product struct {
	ID          string `json:"id" gorm:"primaryKey"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	Tags        []Tag  `json:"tags" gorm:"many2many:product_tags;"`
}

type CatalogSizeResponse struct {
	Size int `json:"size"`
}

type ProductRequest struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       *int     `json:"price"`
	Tags        []string `json:"tags"`
}

// Validate trims and normalises the request in place.
func (r *ProductRequest) Validate() error {
	r.ID = strings.TrimSpace(r.ID)
	r.Name = strings.TrimSpace(r.Name)

	if r.ID != "" && !productIDPattern.MatchString(r.ID) {
		return errors.New("id must be 1-64 characters of letters, digits, '-' or '_'")
	}

	if r.Name == "" {
		return errors.New("name is required")
	}

	if r.Price == nil {
		return errors.New("price is required")
	}

	if *r.Price < 0 {
		return errors.New("price must be zero or greater")
	}

	if r.Tags != nil {
		seen := make(map[string]bool, len(r.Tags))
		tags := make([]string, 0, len(r.Tags))

		for _, tag := range r.Tags {
			tag = strings.ToLower(strings.TrimSpace(tag))
			if tag == "" {
				return errors.New("tag names must not be empty")
			}

			if !seen[tag] {
				seen[tag] = true
				tags = append(tags, tag)
			}
		}

		r.Tags = tags
	}

	return nil
}
