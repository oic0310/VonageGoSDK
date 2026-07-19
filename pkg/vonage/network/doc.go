// Package network implements the Vonage Network APIs (CAMARA): SIM Swap and
// Number Verification.
//
// The Network APIs are OAuth2 protected. OAuthClient obtains access tokens
// using either the CIBA backend flow (bc-authorize + token, used by SIM Swap)
// or the three-legged authorization code flow (used by Number Verification),
// authenticating to the token endpoints with an application JWT.
//
//	creds, _ := vonage.NewCredentials(vonage.WithApplication(appID, privateKeyPEM))
//	simSwap, _ := network.NewSIMSwapClientFromCredentials(creds)
//	swapped, err := simSwap.Check(ctx, "+819012345678", 240)
//
// All base URLs can be overridden for tests via WithBaseURL and WithAuthURL.
package network
