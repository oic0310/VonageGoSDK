// Package numbers provides a client for the Vonage Numbers API.
//
// It lists numbers owned by the account, searches numbers available for
// purchase, and buys, cancels and updates numbers.
//
// All endpoints live on https://rest.nexmo.com and authenticate with
// api_key/api_secret parameters (query for GET, form fields for POST).
// The buy/cancel/update endpoints report failures with an "error-code"
// other than "200"; such responses are mapped to *Error.
package numbers
