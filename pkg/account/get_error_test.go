package account

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The Fleet API puts the reason in the response body: an expired token, or the base URL a client
// in the wrong region has to use. A bare status code throws that away.
func TestGetReportsTheErrorBody(t *testing.T) {
	const body = `{"response":null,"error":"user out of region, use base URL: https://fleet-api.prd.eu.vn.cloud.tesla.com","error_description":""}`
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusMisdirectedRequest)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	account := Account{Host: strings.TrimPrefix(server.URL, "https://"), client: *server.Client()}
	_, err := account.Get(context.Background(), "api/1/vehicles")
	if err == nil {
		t.Fatal("Get reported success for a 421 response")
	}
	if !strings.Contains(err.Error(), "use base URL") {
		t.Fatalf("error does not carry the server's reason: %s", err)
	}
}
