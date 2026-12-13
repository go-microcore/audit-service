// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package logs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"go.microcore.dev/audit-service/pkg/domain"
	"go.microcore.dev/audit-service/pkg/port/inbound/logs"
	logsrepo "go.microcore.dev/audit-service/pkg/port/outbound/logs/repository"
)

type (
	// ServiceConfig configures the logs service.
	ServiceConfig struct {
		Logger         *slog.Logger
		LogsRepository logsrepo.Repository
	}

	service struct {
		logger         *slog.Logger
		logsRepository logsrepo.Repository
	}
)

// NewService creates a new logs service.
func NewService(config *ServiceConfig) logs.Logs {
	return &service{
		logger:         config.Logger,
		logsRepository: config.LogsRepository,
	}
}

func (s *service) CreateLog(
	ctx context.Context,
	data logs.CreateLogData,
) (*domain.Log, error) {
	// Create log
	res, err := s.logsRepository.CreateLog(
		ctx,
		logsrepo.CreateLogData(data),
	)
	if err != nil {
		if errors.Is(err, logsrepo.ErrLogAlreadyExists) {
			res, err := s.logsRepository.GetLog(
				ctx,
				data.ID,
			)
			if err != nil {
				return nil, fmt.Errorf("get log after duplicate: %w", err)
			}

			return res, nil
		}

		return nil, fmt.Errorf("create log: %w", err)
	}

	return res, nil
}

func (s *service) SearchLogs(
	ctx context.Context,
	data logs.SearchLogsData,
) (*logs.SearchLogsResult, error) {
	// Search logs
	res, err := s.logsRepository.SearchLogs(
		ctx,
		logsrepo.SearchLogsData{
			Filter:     logsrepo.SearchLogsFilterData(data.Filter),
			Pagination: logsrepo.SearchLogsPaginationData(data.Pagination),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search logs: %w", err)
	}

	return &logs.SearchLogsResult{
		Items:      res.Items,
		Page:       res.Page,
		Limit:      res.Limit,
		SortBy:     res.SortBy,
		Descending: res.Descending,
		Total:      res.Total,
	}, nil
}
