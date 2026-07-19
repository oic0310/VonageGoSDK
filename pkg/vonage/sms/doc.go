// Package sms implements the legacy Vonage SMS API
// (https://rest.nexmo.com/sms/json).
//
// The client is created from shared credentials:
//
//	creds, _ := vonage.NewCredentials(vonage.WithAPIKey("key", "secret"))
//	client, _ := sms.NewClientFromCredentials(creds)
//	resp, err := client.SendSMS(ctx, "Acme", "+819012345678", "hello")
//
// Requests are form encoded and authenticated with api_key/api_secret, or,
// when the client is configured with WithSignatureSecret, with a signed
// request ("sig" + "timestamp" parameters instead of api_secret).
//
// The package also exposes GenerateSignature and VerifySignature so inbound
// webhook parameters signed by Vonage can be verified.
package sms
