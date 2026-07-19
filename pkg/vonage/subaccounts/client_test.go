package subaccounts

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

func newTestClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	creds, err := vonage.NewCredentials(vonage.WithAPIKey("primary", "secret"))
	if err != nil {
		t.Fatalf("NewCredentials: %v", err)
	}
	c, err := NewClientFromCredentials(creds, WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("NewClientFromCredentials: %v", err)
	}
	return c
}

func checkBasicAuth(t *testing.T, r *http.Request) {
	t.Helper()
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("primary:secret"))
	if got := r.Header.Get("Authorization"); got != want {
		t.Errorf("Authorization = %q, want %q", got, want)
	}
}

func TestList(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBasicAuth(t, r)
		if r.URL.Path != "/accounts/primary/subaccounts" || r.Method != http.MethodGet {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"_embedded":{"primary_account":{"api_key":"primary","name":"Primary","primary_account_api_key":"primary","use_primary_account_balance":true,"suspended":false,"balance":100.25,"credit_limit":-100.0,"created_at":"2026-01-01T00:00:00Z"},"subaccounts":[{"api_key":"sub1","name":"Sub 1","primary_account_api_key":"primary","use_primary_account_balance":true,"suspended":false,"balance":null,"credit_limit":null,"created_at":"2026-02-01T00:00:00Z"}]}}`))
	}))

	list, err := c.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if list.PrimaryAccount == nil || list.PrimaryAccount.APIKey != "primary" {
		t.Errorf("unexpected primary %+v", list.PrimaryAccount)
	}
	if list.PrimaryAccount.Balance == nil || *list.PrimaryAccount.Balance != 100.25 {
		t.Errorf("unexpected primary balance %+v", list.PrimaryAccount.Balance)
	}
	if len(list.Subaccounts) != 1 || list.Subaccounts[0].APIKey != "sub1" {
		t.Errorf("unexpected subaccounts %+v", list.Subaccounts)
	}
	if list.Subaccounts[0].Balance != nil {
		t.Errorf("expected nil balance for shared-balance subaccount")
	}
}

func TestCreateGetUpdate(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBasicAuth(t, r)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/accounts/primary/subaccounts":
			var body CreateSubaccountRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Name != "Sub 2" || body.Secret != "s3cret!" {
				t.Errorf("unexpected body %+v", body)
			}
			w.Write([]byte(`{"api_key":"sub2","name":"Sub 2","secret":"s3cret!","primary_account_api_key":"primary","use_primary_account_balance":false,"suspended":false,"balance":0,"credit_limit":0,"created_at":"2026-03-01T00:00:00Z"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/accounts/primary/subaccounts/sub2":
			w.Write([]byte(`{"api_key":"sub2","name":"Sub 2","primary_account_api_key":"primary","use_primary_account_balance":false,"suspended":false,"balance":0,"credit_limit":0,"created_at":"2026-03-01T00:00:00Z"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/accounts/primary/subaccounts/sub2":
			var body map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body["suspended"] != true {
				t.Errorf("unexpected body %v", body)
			}
			if _, ok := body["name"]; ok {
				t.Errorf("name should be omitted: %v", body)
			}
			w.Write([]byte(`{"api_key":"sub2","name":"Sub 2","primary_account_api_key":"primary","use_primary_account_balance":false,"suspended":true,"balance":0,"credit_limit":0,"created_at":"2026-03-01T00:00:00Z"}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	ctx := context.Background()

	created, err := c.Create(ctx, &CreateSubaccountRequest{Name: "Sub 2", Secret: "s3cret!"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.APIKey != "sub2" || created.Secret != "s3cret!" {
		t.Errorf("unexpected created %+v", created)
	}

	got, err := c.Get(ctx, "sub2")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.APIKey != "sub2" {
		t.Errorf("got.APIKey = %q", got.APIKey)
	}

	suspended := true
	updated, err := c.Update(ctx, "sub2", &UpdateSubaccountRequest{Suspended: &suspended})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !updated.Suspended {
		t.Error("expected suspended subaccount")
	}
}

func TestBalanceTransfers(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBasicAuth(t, r)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/accounts/primary/balance-transfers":
			if got := r.URL.Query().Get("subaccount"); got != "sub1" {
				t.Errorf("subaccount = %q", got)
			}
			w.Write([]byte(`{"_embedded":{"balance_transfers":[{"balance_transfer_id":"bt-1","amount":12.5,"from":"primary","to":"sub1","reference":"topup","created_at":"2026-04-01T00:00:00Z"}]}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/accounts/primary/balance-transfers":
			var body TransferRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.From != "primary" || body.To != "sub1" || body.Amount != 12.5 {
				t.Errorf("unexpected body %+v", body)
			}
			w.Write([]byte(`{"balance_transfer_id":"bt-2","amount":12.5,"from":"primary","to":"sub1","reference":"topup","created_at":"2026-04-02T00:00:00Z"}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))

	ctx := context.Background()

	transfers, err := c.ListBalanceTransfers(ctx, &ListTransfersOptions{Subaccount: "sub1"})
	if err != nil {
		t.Fatalf("ListBalanceTransfers: %v", err)
	}
	if len(transfers) != 1 || transfers[0].ID != "bt-1" {
		t.Errorf("unexpected transfers %+v", transfers)
	}

	created, err := c.TransferBalance(ctx, &TransferRequest{From: "primary", To: "sub1", Amount: 12.5, Reference: "topup"})
	if err != nil {
		t.Fatalf("TransferBalance: %v", err)
	}
	if created.ID != "bt-2" {
		t.Errorf("created.ID = %q", created.ID)
	}
}

func TestCreditTransfers(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBasicAuth(t, r)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/accounts/primary/credit-transfers":
			w.Write([]byte(`{"_embedded":{"credit_transfers":[{"credit_transfer_id":"ct-1","amount":5,"from":"primary","to":"sub1","reference":"","created_at":"2026-04-01T00:00:00Z"}]}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/accounts/primary/credit-transfers":
			w.Write([]byte(`{"credit_transfer_id":"ct-2","amount":5,"from":"primary","to":"sub1","reference":"","created_at":"2026-04-02T00:00:00Z"}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))

	ctx := context.Background()

	transfers, err := c.ListCreditTransfers(ctx, nil)
	if err != nil {
		t.Fatalf("ListCreditTransfers: %v", err)
	}
	if len(transfers) != 1 || transfers[0].ID != "ct-1" {
		t.Errorf("unexpected transfers %+v", transfers)
	}

	created, err := c.TransferCredit(ctx, &TransferRequest{From: "primary", To: "sub1", Amount: 5})
	if err != nil {
		t.Fatalf("TransferCredit: %v", err)
	}
	if created.ID != "ct-2" {
		t.Errorf("created.ID = %q", created.ID)
	}
}

func TestTransferNumber(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkBasicAuth(t, r)
		if r.URL.Path != "/accounts/primary/transfer-number" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body NumberTransferRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Number != "81900000001" || body.Country != "JP" {
			t.Errorf("unexpected body %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"from":"primary","to":"sub1","number":"81900000001","country":"JP"}`))
	}))

	res, err := c.TransferNumber(context.Background(), &NumberTransferRequest{
		From: "primary", To: "sub1", Number: "81900000001", Country: "JP",
	})
	if err != nil {
		t.Fatalf("TransferNumber: %v", err)
	}
	if res.To != "sub1" || res.Number != "81900000001" {
		t.Errorf("unexpected result %+v", res)
	}
}

func TestTransferBalanceErrorMapping(t *testing.T) {
	c := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"type":"https://developer.nexmo.com/api-errors#invalid-api-key","title":"Invalid API Key","detail":"Invalid or missing sub-account key"}`))
	}))

	_, err := c.TransferBalance(context.Background(), &TransferRequest{From: "primary", To: "nope", Amount: 1})
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *vonage.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vonage.Error, got %T", err)
	}
	if apiErr.StatusCode != http.StatusUnprocessableEntity || apiErr.Title != "Invalid API Key" {
		t.Errorf("unexpected error %+v", apiErr)
	}
}

func TestNewClientFromCredentialsRequiresAPIKey(t *testing.T) {
	creds, _ := vonage.NewCredentials()
	if _, err := NewClientFromCredentials(creds); err == nil {
		t.Fatal("expected error for missing API key")
	}
}
