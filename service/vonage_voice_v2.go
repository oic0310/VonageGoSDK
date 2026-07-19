// Package service provides backward-compatible aliases for the top-level
// service package. It exists so that code importing
// github.com/oic0310/VonageGoSDK/internal/service keeps compiling.
//
// Deprecated: import github.com/oic0310/VonageGoSDK/service instead.
package service

import (
	svc "github.com/oic0310/VonageGoSDK/service"
)

// Shared compat types.
type (
	Config             = svc.Config
	VonageSecrets      = svc.VonageSecrets
	NCCO               = svc.NCCO
	NCCOAction         = svc.NCCOAction
	CreateCallResponse = svc.CreateCallResponse
	CallInfo           = svc.CallInfo
)

// VonageServiceV2 is an alias for the top-level service package type.
//
// Deprecated: use github.com/oic0310/VonageGoSDK/service.VonageServiceV2.
type VonageServiceV2 = svc.VonageServiceV2

// NewVonageServiceV2 forwards to the top-level service package.
var NewVonageServiceV2 = svc.NewVonageServiceV2
