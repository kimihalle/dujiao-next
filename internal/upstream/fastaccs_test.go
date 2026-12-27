package upstream

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestFastAccsClientRequest(t *testing.T) {
	var gotMethod, gotPath, gotKey, gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotKey = r.Method, r.URL.String(), r.Header.Get("X-Api-Key")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"balance":12.5,"currency":"USD"}`))
	}))
	defer server.Close()

	client := NewFastAccsClient(server.URL, "fas_test_secret")
	payload := json.RawMessage(`{"amount":25,"method":"cryptobot"}`)
	result, contentType, err := client.Request(context.Background(), http.MethodPost, "/deposits", url.Values{"source": {"admin"}}, payload)
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/deposits?source=admin" || gotKey != "fas_test_secret" {
		t.Fatalf("unexpected request: method=%q path=%q key=%q", gotMethod, gotPath, gotKey)
	}
	if gotBody != string(payload) || contentType != "application/json" || string(result) != `{"balance":12.5,"currency":"USD"}` {
		t.Fatalf("unexpected request/response body: request=%q response=%q content-type=%q", gotBody, result, contentType)
	}
}

func TestFastAccsClientDoesNotForwardKeyOnRedirect(t *testing.T) {
	var receivedKey string
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedKey = r.Header.Get("X-Api-Key")
	}))
	defer destination.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()

	_, _, err := NewFastAccsClient(redirect.URL, "fas_test_secret").Request(context.Background(), http.MethodGet, "/balance", nil, nil)
	if err == nil {
		t.Fatal("expected redirect status to be rejected")
	}
	if receivedKey != "" {
		t.Fatalf("API key was forwarded after redirect: %q", receivedKey)
	}
}
