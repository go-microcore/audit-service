// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"context"

	"github.com/google/uuid"
	"go.microcore.dev/audit-service/pkg/domain"
)

type (
	// Repository defines the logs repository contract.
	Repository interface {
		CreateLog(
			ctx context.Context,
			data CreateLogData,
		) (*domain.Log, error)

		GetLog(
			ctx context.Context,
			id uuid.UUID,
		) (*domain.Log, error)

		SearchLogs(
			ctx context.Context,
			data SearchLogsData,
		) (*SearchLogsResult, error)
	}
)
