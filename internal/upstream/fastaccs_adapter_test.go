package upstream

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/shopspring/decimal"
)

func TestFastAccsAdapterMapsCatalogAndKeepsStringProductReference(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "fas_test_key" {
			t.Errorf("missing provider key")
		}
		switch r.URL.Path {
		case "/api/v1/products":
			_, _ = w.Write([]byte(`{"products":[{"id":"canada","position":"+1 Canada","name":{"zh":"加拿大","en":"Canada","ru":"Канада"},"phone_code":"+1","stock":17,"price":0.8,"currency":"USD","tiers":[{"from":10,"price":0.7}],"has_2fa":true,"formats":["txt"]}]}`))
		case "/api/v1/products/canada":
			_, _ = w.Write([]byte(`{"id":"canada","position":"+1 Canada","name":{"zh":"加拿大","en":"Canada"},"phone_code":"+1","stock":17,"price":0.8,"currency":"USD"}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	adapter := NewFastAccsAdapter(&siteconnectiondomain.Connection{BaseURL: server.URL, ApiSecret: "fas_test_key"})
	catalog, err := adapter.ListProducts(context.Background(), ListProductsOpts{Page: 1, PageSize: 50})
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	if catalog.Total != 1 || len(catalog.Items) != 1 {
		t.Fatalf("unexpected catalog: %+v", catalog)
	}
	product := catalog.Items[0]
	if product.ExternalRef != "canada" || product.FulfillmentType != "auto" || product.Title["zh-CN"] != "加拿大 +1" || product.Title["en-US"] != "Canada +1" {
		t.Fatalf("product was not normalized: %+v", product)
	}
	if len(product.Images) != 0 {
		t.Fatalf("Fast accs product unexpectedly acquired images: %#v", product.Images)
	}
	if product.SKUs[0].ExternalRef != "canada" || product.SKUs[0].StockQuantity != 17 {
		t.Fatalf("SKU reference or stock was lost: %+v", product.SKUs[0])
	}

	detail, err := adapter.GetProductByRef(context.Background(), "canada")
	if err != nil || detail.ExternalRef != "canada" {
		t.Fatalf("GetProductByRef = %#v, %v", detail, err)
	}
}

func TestFastAccsAdapterFallsBackToLeadingPhoneCode(t *testing.T) {
	product := mapFastAccsProduct(fastAccsProduct{
		ID:       "spain",
		Position: "+34 Spain",
		Name:     map[string]interface{}{"zh": "西班牙", "en": "Spain"},
		Price:    json.RawMessage("1.2"),
	})

	if product.PhoneCode != "+34" {
		t.Fatalf("PhoneCode = %q, want +34", product.PhoneCode)
	}
	if got := product.Title["zh-CN"]; got != "西班牙 +34" {
		t.Fatalf("zh-CN title = %v, want 西班牙 +34", got)
	}
	if got := product.Title["en-US"]; got != "Spain +34" {
		t.Fatalf("en-US title = %v, want Spain +34", got)
	}
}

func TestFastAccsAdapterQuotesAndAutomaticallyDeliversReadyOrders(t *testing.T) {
	var quoted, ordered bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/quote":
			quoted = true
			var body struct {
				Items []struct {
					Product  string `json:"product"`
					Quantity int    `json:"quantity"`
				} `json:"items"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Items) != 1 || body.Items[0].Product != "canada" || body.Items[0].Quantity != 2 {
				t.Errorf("unexpected quote request: %+v, err=%v", body, err)
			}
			_, _ = w.Write([]byte(`{"total":1.60,"enough_stock":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/orders":
			ordered = true
			var body struct {
				Product       string          `json:"product"`
				Quantity      int             `json:"quantity"`
				ClientOrderID string          `json:"client_order_id"`
				ExpectedTotal json.RawMessage `json:"expected_total"`
				AllowPartial  bool            `json:"allow_partial"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode order request: %v", err)
			}
			expectedTotal, totalErr := decimal.NewFromString(strings.TrimSpace(string(body.ExpectedTotal)))
			if body.Product != "canada" || body.Quantity != 2 || body.ClientOrderID != "LOCAL-100" || totalErr != nil || !expectedTotal.Equal(decimal.RequireFromString("1.60")) || body.AllowPartial {
				t.Errorf("unexpected order request: %+v (parse error: %v)", body, totalErr)
			}
			_, _ = w.Write([]byte(`{"id":731,"client_order_id":"LOCAL-100","status":"ready","count":2,"total":1.60,"accounts":[{"id":25419,"phone":"+15550000001","twofa":"secret"}]}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	adapter := NewFastAccsAdapter(&siteconnectiondomain.Connection{BaseURL: server.URL, ApiSecret: "fas_test_key"})
	result, err := adapter.CreateOrder(context.Background(), CreateUpstreamOrderReq{
		ProductRef: "canada", Quantity: 2, DownstreamOrderNo: "LOCAL-100",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if !quoted || !ordered || !result.OK || result.Status != "delivered" || result.OrderID != 731 {
		t.Fatalf("unexpected result: %+v (quoted=%v ordered=%v)", result, quoted, ordered)
	}
	if result.Fulfillment == nil || result.Fulfillment.DeliveryData["accounts"] == nil {
		t.Fatalf("ready order did not carry account delivery data: %+v", result.Fulfillment)
	}
	if strings.Contains(result.Fulfillment.Payload, "15550000001") {
		t.Fatalf("raw phone should be replaced by the generated delivery link: %q", result.Fulfillment.Payload)
	}
}

func TestFastAccsAdapterStopsWhenQuoteReportsNoStock(t *testing.T) {
	orderCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/quote" {
			_, _ = w.Write([]byte(`{"total":0,"enough_stock":false}`))
			return
		}
		if r.URL.Path == "/api/v1/orders" {
			orderCalls++
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	adapter := NewFastAccsAdapter(&siteconnectiondomain.Connection{BaseURL: server.URL, ApiSecret: "fas_test_key"})
	result, err := adapter.CreateOrder(context.Background(), CreateUpstreamOrderReq{ProductRef: "canada", Quantity: 1, DownstreamOrderNo: "LOCAL-101"})
	if err != nil || result.OK || result.ErrorCode != "insufficient_stock" || orderCalls != 0 {
		t.Fatalf("unexpected no-stock result: %+v, err=%v, order calls=%d", result, err, orderCalls)
	}
}

func TestFastAccsAdapterExpandsReadyOrderToLoadAccountRows(t *testing.T) {
	var expandedRequested bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/quote":
			_, _ = w.Write([]byte(`{"total":0.38,"enough_stock":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/orders":
			_, _ = w.Write([]byte(`{"id":732,"client_order_id":"LOCAL-102","status":"checking","total":0.38}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/orders/732" && r.URL.Query().Get("include") == "":
			_, _ = w.Write([]byte(`{"id":732,"client_order_id":"LOCAL-102","status":"ready","count":1,"total":0.38}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/orders/732" && r.URL.Query().Get("include") == "sessions":
			expandedRequested = true
			_, _ = w.Write([]byte(`{"id":732,"client_order_id":"LOCAL-102","status":"ready","count":1,"total":0.38,"accounts":[{"id":25420,"phone":"+15550000002","twofa":"private"}]}`))
		default:
			t.Errorf("unexpected request %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	adapter := NewFastAccsAdapter(&siteconnectiondomain.Connection{BaseURL: server.URL, ApiSecret: "fas_test_key"})
	created, err := adapter.CreateOrder(context.Background(), CreateUpstreamOrderReq{
		ProductRef: "canada", Quantity: 1, DownstreamOrderNo: "LOCAL-102",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if created.Status != "processing" || created.Fulfillment != nil {
		t.Fatalf("checking order should remain processing: %+v", created)
	}

	detail, err := adapter.GetOrder(context.Background(), created.OrderID)
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	if !expandedRequested || detail.Status != "delivered" || detail.Fulfillment == nil {
		t.Fatalf("ready order was not expanded into a delivery: %+v (expanded=%v)", detail, expandedRequested)
	}
	accounts, ok := detail.Fulfillment.DeliveryData["accounts"].([]interface{})
	if !ok || len(accounts) != 1 {
		t.Fatalf("expected one account delivery row, got %#v", detail.Fulfillment.DeliveryData["accounts"])
	}
}

func TestFastAccsAdapterDoesNotReportReadyWithoutDeliveryData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/orders/733" {
			_, _ = w.Write([]byte(`{"id":733,"client_order_id":"LOCAL-103","status":"ready","count":1,"total":0.38}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	adapter := NewFastAccsAdapter(&siteconnectiondomain.Connection{BaseURL: server.URL, ApiSecret: "fas_test_key"})
	if _, err := adapter.GetOrder(context.Background(), 733); err == nil {
		t.Fatal("GetOrder should not report a ready order without account delivery data")
	}
}
