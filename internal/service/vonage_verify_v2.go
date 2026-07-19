package service

import (
	svc "github.com/oic0310/VonageGoSDK/service"
)

// Verify compat aliases.
type (
	VerifyStartResponse = svc.VerifyStartResponse
	VerifyCheckResponse = svc.VerifyCheckResponse
)

// VonageVerifyServiceV2 is an alias for the top-level service package type.
//
// Deprecated: use github.com/oic0310/VonageGoSDK/service.VonageVerifyServiceV2.
type VonageVerifyServiceV2 = svc.VonageVerifyServiceV2

// NewVonageVerifyServiceV2 forwards to the top-level service package.
var NewVonageVerifyServiceV2 = svc.NewVonageVerifyServiceV2
