// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package repository

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrLogAlreadyExists indicates that a log with the same ID already exists.
	ErrLogAlreadyExists = errors.New(
		errors.ErrAlreadyExists,
		"log already exists",
		"LOG_ALREADY_EXISTS",
	)

	// ErrLogNotFound is returned when a log with the specified ID does not exist.
	ErrLogNotFound = errors.New(
		errors.ErrNotFound,
		"log not found",
		"LOG_NOT_FOUND",
	)

	// ErrInvalidActorType indicates that actor type is invalid.
	ErrInvalidActorType = errors.New(
		errors.ErrValidation,
		"invalid actor type",
		"INVALID_ACTOR_TYPE",
	)

	// ErrInvalidActorData indicates that actor data is invalid.
	ErrInvalidActorData = errors.New(
		errors.ErrValidation,
		"invalid actor data",
		"INVALID_ACTOR_DATA",
	)

	// ErrInvalidService indicates that service is invalid.
	ErrInvalidService = errors.New(
		errors.ErrValidation,
		"invalid service",
		"INVALID_SERVICE",
	)

	// ErrInvalidNamespace indicates that namespace is invalid.
	ErrInvalidNamespace = errors.New(
		errors.ErrValidation,
		"invalid namespace",
		"INVALID_NAMESPACE",
	)

	// ErrInvalidResource indicates that resource is invalid.
	ErrInvalidResource = errors.New(
		errors.ErrValidation,
		"invalid resource",
		"INVALID_RESOURCE",
	)

	// ErrInvalidAction indicates that action is invalid.
	ErrInvalidAction = errors.New(
		errors.ErrValidation,
		"invalid action",
		"INVALID_ACTION",
	)

	// ErrInvalidResultStatus indicates that result status is invalid.
	ErrInvalidResultStatus = errors.New(
		errors.ErrValidation,
		"invalid result status",
		"INVALID_RESULT_STATUS",
	)
)
