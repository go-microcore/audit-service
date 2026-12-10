// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// AuditInit creates initial tables and indexes.
func AuditInit() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "audit_init",
		Migrate: func(tx *gorm.DB) error {
			// Create tables
			if err := tx.Exec(`
				CREATE TABLE IF NOT EXISTS audit_logs (
					id UUID PRIMARY KEY,
					created TIMESTAMPTZ NOT NULL,

					actor_type TEXT,
					actor_id TEXT,

					service TEXT NOT NULL,
					namespace TEXT NOT NULL,
					resource TEXT NOT NULL,
					action TEXT NOT NULL,

					metadata JSONB,

					result_status TEXT NOT NULL,
					result_details JSONB,

					client JSONB,

					trace_id TEXT,
					span_id TEXT,

					CONSTRAINT audit_logs_actor_type_valid
						CHECK (
							actor_type IS NULL
							OR actor_type IN (
								'LOG_ACTOR_TYPE_ACCOUNT', 
								'LOG_ACTOR_TYPE_SERVICE'
							)
						),

					CONSTRAINT audit_logs_actor_id_required
						CHECK (
							(actor_type IS NULL AND actor_id IS NULL)
							OR
							(actor_type IS NOT NULL AND actor_id IS NOT NULL)
						),

					CONSTRAINT audit_logs_service_not_empty
						CHECK (length(trim(service)) > 0),

					CONSTRAINT audit_logs_namespace_not_empty
						CHECK (length(trim(namespace)) > 0),

					CONSTRAINT audit_logs_resource_not_empty
						CHECK (length(trim(resource)) > 0),

					CONSTRAINT audit_logs_action_not_empty
						CHECK (length(trim(action)) > 0),

					CONSTRAINT audit_logs_result_status_valid
						CHECK (result_status IN (
							'LOG_RESULT_STATUS_SUCCESS', 
							'LOG_RESULT_STATUS_ERROR'
						))
				);
			`).Error; err != nil {
				return err
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// Drop tables
			if err := tx.Exec(`
				DROP TABLE IF EXISTS audit_logs;
			`).Error; err != nil {
				return err
			}

			return nil
		},
	}
}
