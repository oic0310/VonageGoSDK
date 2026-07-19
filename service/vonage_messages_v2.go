package service

import (
	svc "github.com/oic0310/VonageGoSDK/service"
)

// SendSMSResponse is an alias for the top-level service package type.
type SendSMSResponse = svc.SendSMSResponse

// VonageMessagesServiceV2 is an alias for the top-level service package type.
//
// Deprecated: use github.com/oic0310/VonageGoSDK/service.VonageMessagesServiceV2.
type VonageMessagesServiceV2 = svc.VonageMessagesServiceV2

// NewVonageMessagesServiceV2 forwards to the top-level service package.
var NewVonageMessagesServiceV2 = svc.NewVonageMessagesServiceV2
