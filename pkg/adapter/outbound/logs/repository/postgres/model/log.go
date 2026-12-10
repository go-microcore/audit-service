// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package model

import (
	"time"

	"github.com/google/uuid"
	"go.microcore.dev/audit-service/pkg/domain"
	"gorm.io/datatypes"
)

type (
	// Log represents an audit log stored in the database.
	Log struct {
		ID            uuid.UUID                          `gorm:"column:id"`
		Created       time.Time                          `gorm:"column:created"`
		ActorType     *domain.LogActorType               `gorm:"column:actor_type"`
		ActorID       *string                            `gorm:"column:actor_id"`
		Service       string                             `gorm:"column:service"`
		Namespace     string                             `gorm:"column:namespace"`
		Resource      string                             `gorm:"column:resource"`
		Action        string                             `gorm:"column:action"`
		Metadata      datatypes.JSONType[map[string]any] `gorm:"column:metadata"`
		ResultStatus  domain.LogResultStatus             `gorm:"column:result_status"`
		ResultDetails datatypes.JSONType[map[string]any] `gorm:"column:result_details"`
		Client        datatypes.JSONType[map[string]any] `gorm:"column:client"`
		TraceID       *string                            `gorm:"column:trace_id"`
		SpanID        *string                            `gorm:"column:span_id"`
	}
)

// TableName returns the database table name for Log model.
func (Log) TableName() string {
	return "audit_logs"
}
