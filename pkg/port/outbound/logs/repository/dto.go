// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"time"

	"github.com/google/uuid"
	"go.microcore.dev/audit-service/pkg/domain"
)

type (
	// Data

	// CreateLogData contains the fields required to create a log.
	CreateLogData struct {
		ID            uuid.UUID
		Created       time.Time
		ActorType     *domain.LogActorType
		ActorID       *string
		Service       string
		Namespace     string
		Resource      string
		Action        string
		Metadata      map[string]any
		ResultStatus  domain.LogResultStatus
		ResultDetails map[string]any
		Client        map[string]any
		TraceID       *string
		SpanID        *string
	}

	// SearchLogsData defines the filters and pagination options used to search for logs.
	SearchLogsData struct {
		Filter     SearchLogsFilterData
		Pagination SearchLogsPaginationData
	}

	// SearchLogsFilterData defines the filters used to narrow down log search results.
	SearchLogsFilterData struct {
		ID           []uuid.UUID
		ActorType    []domain.LogActorType
		ActorID      []string
		Service      []string
		Namespace    []string
		Resource     []string
		Action       []string
		ResultStatus []domain.LogResultStatus
		TraceID      []string
		SpanID       []string
	}

	// SearchLogsPaginationData defines the pagination and sorting options for log search results.
	SearchLogsPaginationData struct {
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
	}

	// Results

	// SearchLogsResult contains the logs matching the search criteria and the pagination metadata.
	SearchLogsResult struct {
		Items      []domain.Log
		Page       uint32
		Limit      uint32
		SortBy     string
		Descending bool
		Total      uint64
	}
)

const (
	paginationPage   = 1
	paginationLimit  = 20
	paginationSortBy = 100
)

// Normalize applies default values and enforces pagination limits.
func (p *SearchLogsPaginationData) Normalize() {
	if p.Page < paginationPage {
		p.Page = paginationPage
	}

	if p.Limit < paginationLimit {
		p.Limit = paginationLimit
	}

	if p.Limit > paginationSortBy {
		p.Limit = paginationSortBy
	}

	if p.SortBy == "" {
		p.SortBy = "created"
	}
}
