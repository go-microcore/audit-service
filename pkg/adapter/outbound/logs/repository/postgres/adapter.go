// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"go.microcore.dev/audit-service/pkg/adapter/outbound/logs/repository/postgres/model"
	"go.microcore.dev/audit-service/pkg/domain"
	"go.microcore.dev/audit-service/pkg/port/outbound/logs/repository"
	"go.microcore.dev/runtime/db/postgres"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type (
	// AdapterConfig provides logs repository adapter configuration.
	AdapterConfig struct {
		Logger          *slog.Logger
		PostgresManager postgres.Manager
	}

	adapter struct {
		logger          *slog.Logger
		postgresManager postgres.Manager
	}
)

// NewAdapter returns a new PostgreSQL logs repository adapter.
func NewAdapter(config *AdapterConfig) repository.Repository {
	return &adapter{
		logger:          config.Logger,
		postgresManager: config.PostgresManager,
	}
}

// CreateLog creates a log record and returns it.
func (a *adapter) CreateLog(
	ctx context.Context,
	data repository.CreateLogData,
) (*domain.Log, error) {
	// Normalize nil maps to `{}` to avoid NULL JSON values.
	if data.Metadata == nil {
		data.Metadata = map[string]any{}
	}

	if data.ResultDetails == nil {
		data.ResultDetails = map[string]any{}
	}

	if data.Client == nil {
		data.Client = map[string]any{}
	}

	// Create model
	obj := model.Log{
		ID:            data.ID,
		Created:       data.Created,
		ActorType:     data.ActorType,
		ActorID:       data.ActorID,
		Service:       data.Service,
		Namespace:     data.Namespace,
		Resource:      data.Resource,
		Action:        data.Action,
		Metadata:      datatypes.NewJSONType(data.Metadata),
		ResultStatus:  data.ResultStatus,
		ResultDetails: datatypes.NewJSONType(data.ResultDetails),
		Client:        datatypes.NewJSONType(data.Client),
		TraceID:       data.TraceID,
		SpanID:        data.SpanID,
	}

	// Save model to database
	transaction := a.postgresManager.Client().
		WithContext(ctx).
		Clauses(
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "id"}},
				DoNothing: true,
			},
		).
		Create(&obj)

	if transaction.Error != nil {
		if err := mapError(transaction.Error); err != nil {
			return nil, err
		}

		return nil, fmt.Errorf("create: %w", transaction.Error)
	}

	if transaction.RowsAffected == 0 {
		return nil, repository.ErrLogAlreadyExists
	}

	return mapLog(obj), nil
}

// GetLog returns the log with the given ID.
func (a *adapter) GetLog(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Log, error) {
	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Where("id = ?", id)

	var item model.Log

	// Get item from database
	if err := query.
		First(&item).
		Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repository.ErrLogNotFound
		}

		return nil, fmt.Errorf("find: %w", err)
	}

	return mapLog(item), nil
}

// SearchLogs returns logs that match the given filters and pagination options.
func (a *adapter) SearchLogs(
	ctx context.Context,
	data repository.SearchLogsData,
) (*repository.SearchLogsResult, error) {
	// Normalize pagination
	data.Pagination.Normalize()

	// Create query with context
	query := a.postgresManager.Client().
		WithContext(ctx).
		Model(&model.Log{})

	// Search by id
	if len(data.Filter.ID) > 0 {
		query = query.Where("id IN ?", data.Filter.ID)
	}

	// Search by actor_type
	if len(data.Filter.ActorType) > 0 {
		query = query.Where("actor_type IN ?", data.Filter.ActorType)
	}

	// Search by actor_id
	if len(data.Filter.ActorID) > 0 {
		query = query.Where("actor_id IN ?", data.Filter.ActorID)
	}

	// Search by service.
	if len(data.Filter.Service) > 0 {
		query = query.Where("service IN ?", data.Filter.Service)
	}

	// Search by namespace
	if len(data.Filter.Namespace) > 0 {
		query = query.Where("namespace IN ?", data.Filter.Namespace)
	}

	// Search by resource
	if len(data.Filter.Resource) > 0 {
		query = query.Where("resource IN ?", data.Filter.Resource)
	}

	// Search by action
	if len(data.Filter.Action) > 0 {
		query = query.Where("action IN ?", data.Filter.Action)
	}

	// Search by result_status
	if len(data.Filter.ResultStatus) > 0 {
		query = query.Where("result_status IN ?", data.Filter.ResultStatus)
	}

	// Search by trace_id
	if len(data.Filter.TraceID) > 0 {
		query = query.Where("trace_id IN ?", data.Filter.TraceID)
	}

	// Search by span_id
	if len(data.Filter.SpanID) > 0 {
		query = query.Where("span_id IN ?", data.Filter.SpanID)
	}

	// Count matching records
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count: %w", err)
	}

	// Define allowed sorting fields
	sortFields := map[string]string{
		"created":       "created",
		"actor_type":    "actor_type",
		"actor_id":      "actor_id",
		"service":       "service",
		"namespace":     "namespace",
		"resource":      "resource",
		"action":        "action",
		"result_status": "result_status",
	}

	sortBy, ok := sortFields[data.Pagination.SortBy]
	if !ok {
		sortBy = "created"
	}

	// Determine sorting direction
	direction := "ASC"
	if data.Pagination.Descending {
		direction = "DESC"
	}

	// Calculate offset
	offset := (data.Pagination.Page - 1) * data.Pagination.Limit

	items := []model.Log{}

	// Get items from database
	if err := query.
		Order(sortBy + " " + direction).
		Order("id ASC").
		Offset(int(offset)).
		Limit(int(data.Pagination.Limit)).
		Find(&items).Error; err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}

	// Map items to domain
	res := make([]domain.Log, len(items))
	for i := range items {
		res[i] = *mapLog(items[i])
	}

	return &repository.SearchLogsResult{
		Items:      res,
		Page:       data.Pagination.Page,
		Limit:      data.Pagination.Limit,
		SortBy:     sortBy,
		Descending: data.Pagination.Descending,
		Total:      uint64(total),
	}, nil
}

// Helpers

func mapLog(mod model.Log) *domain.Log {
	var actor *domain.LogActor

	if mod.ActorType != nil && mod.ActorID != nil {
		actor = &domain.LogActor{
			Type: *mod.ActorType,
			ID:   *mod.ActorID,
		}
	}

	return &domain.Log{
		ID:      mod.ID,
		Created: mod.Created,
		Actor:   actor,
		Action: domain.LogAction{
			Service:   mod.Service,
			Namespace: mod.Namespace,
			Resource:  mod.Resource,
			Action:    mod.Action,
		},
		Metadata: mod.Metadata.Data(),
		Result: domain.LogResult{
			Status:  mod.ResultStatus,
			Details: mod.ResultDetails.Data(),
		},
		Client: mod.Client.Data(),
		Context: domain.LogContext{
			TraceID: mod.TraceID,
			SpanID:  mod.SpanID,
		},
	}
}

func mapError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.ConstraintName {
		case "audit_logs_actor_type_valid":
			return repository.ErrInvalidActorType
		case "audit_logs_actor_id_required":
			return repository.ErrInvalidActorData
		case "audit_logs_service_not_empty":
			return repository.ErrInvalidService
		case "audit_logs_namespace_not_empty":
			return repository.ErrInvalidNamespace
		case "audit_logs_resource_not_empty":
			return repository.ErrInvalidResource
		case "audit_logs_action_not_empty":
			return repository.ErrInvalidAction
		case "audit_logs_result_status_valid":
			return repository.ErrInvalidResultStatus
		default:
			return err
		}
	}

	return nil
}
