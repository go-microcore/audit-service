// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package logs

import (
	"context"

	"go.microcore.dev/audit-service/pkg/domain"
)

type (
	// Logs defines the logs service contract.
	Logs interface {
		CreateLog(
			ctx context.Context,
			data CreateLogData,
		) (*domain.Log, error)

		SearchLogs(
			ctx context.Context,
			data SearchLogsData,
		) (*SearchLogsResult, error)
	}
)
