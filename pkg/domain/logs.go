// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package domain

import (
	"time"

	"github.com/google/uuid"
)

type (
	// Log is an audit log record with its actor, action, result,
	// metadata, and distributed tracing context.
	Log struct {
		ID       uuid.UUID
		Created  time.Time
		Actor    *LogActor
		Action   LogAction
		Metadata map[string]any
		Result   LogResult
		Client   map[string]any
		Context  LogContext
	}

	// LogActor identifies the account or service that initiated the operation.
	LogActor struct {
		Type LogActorType
		ID   string
	}

	// LogAction identifies the service, namespace, resource, and action
	// associated with the audit record.
	LogAction struct {
		Service   string
		Namespace string
		Resource  string
		Action    string
	}

	// LogResult contains the outcome and additional details of the operation.
	LogResult struct {
		Status  LogResultStatus
		Details map[string]any
	}

	// LogContext contains distributed tracing identifiers associated
	// with the audit record.
	LogContext struct {
		TraceID *string
		SpanID  *string
	}

	// LogActorType identifies the type of actor that initiated the operation.
	LogActorType string

	// LogResultStatus identifies the outcome of the audited operation.
	LogResultStatus string
)

const (
	// LogActorTypeAccount identifies an account as the actor.
	LogActorTypeAccount LogActorType = "LOG_ACTOR_TYPE_ACCOUNT"
	// LogActorTypeService identifies a service as the actor.
	LogActorTypeService LogActorType = "LOG_ACTOR_TYPE_SERVICE"

	// LogResultStatusSuccess indicates the operation completed successfully.
	LogResultStatusSuccess LogResultStatus = "LOG_RESULT_STATUS_SUCCESS"
	// LogResultStatusError indicates the operation failed.
	LogResultStatusError LogResultStatus = "LOG_RESULT_STATUS_ERROR"
)
