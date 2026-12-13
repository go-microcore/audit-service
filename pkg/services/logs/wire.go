//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package logs

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/audit-service/pkg/port/inbound/logs"
	logsrepo "go.microcore.dev/audit-service/pkg/port/outbound/logs/repository"
	"go.microcore.dev/runtime/log"
)

type (
	Options struct {
		LogsRepository logsrepo.Repository
	}
)

func Init(opts *Options) (logs.Logs, error) {
	wire.Build(
		newLogger,
		newService,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("service/logs")
}

func newService(
	opts *Options,
	logger *slog.Logger,
) logs.Logs {
	return NewService(
		&ServiceConfig{
			Logger:         logger,
			LogsRepository: opts.LogsRepository,
		},
	)
}
