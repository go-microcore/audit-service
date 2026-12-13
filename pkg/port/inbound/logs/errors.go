// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package logs

import (
	"go.microcore.dev/runtime/errors"
)

// ErrInvalidTemplateID indicates that a template ID is invalid.
var ErrInvalidTemplateID = errors.New(
	errors.ErrValidation,
	"invalid template id",
	"INVALID_TEMPLATE_ID",
)
