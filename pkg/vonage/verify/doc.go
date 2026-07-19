// Package verify provides a client for the Vonage Verify APIs.
//
// It supports both the legacy Verify v1 API (form-encoded, api_key/api_secret
// authentication) and the Verify v2 API (JSON, application JWT or Basic
// authentication), exposed through a unified high-level interface:
//
//	client, _ := verify.NewClientFromCredentials(creds,
//	    verify.WithBrand("MyApp"),
//	    verify.WithLocale("ja-jp"),
//	    verify.WithCodeLength(6),
//	)
//	result, _ := client.StartVerification(ctx, "81901234567", nil)
//	check, _ := client.CheckVerification(ctx, result.RequestID, userCode)
//
// StartVerification selects Verify v2 when StartOptions.V2Channels is
// non-empty and falls back to Verify v1 otherwise. The client remembers which
// version each request ID was started with so that CheckVerification and
// CancelVerification route to the right API; for unknown request IDs it tries
// v2 first and falls back to v1 on a 404.
//
// Explicit per-version methods (StartV1, CheckV1, StartV2, CheckV2,
// NextWorkflow, ...) and the Verify v2 template/fragment management API are
// also available.
package verify
