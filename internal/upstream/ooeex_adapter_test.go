package upstream

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
)

func TestOOEEXAdapterListsProductsAndCollections(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "hb_live_test" {
			t.Errorf("missing OOEEX API key")
		}
		switch r.URL.Path {
		case "/api/v1/collections":
			_, _ = w.Write([]byte(`{"data":{"collections":[{"id":"collection-uuid","slug":"aged-gmail-accounts","name":{"en":"Aged Gmail","zh":"老 Gmail"}}]}}`))
		case "/api/v1/products":
			if r.URL.Query().Get("collection") != "aged-gmail-accounts" {
				t.Errorf("collection filter = %q", r.URL.Query().Get("collection"))
			}
			_, _ = w.Write([]byte(`{"data":{"products":[{"id":"product-uuid","title":{"en":"Aged Gmail account","zh":"老 Gmail 账号"},"description":"Ready account","price":2.5,"currency":"USD","availableQuantity":13,"collectionId":"collection-uuid","images":["https://cdn.example.test/account.png"]}],"pagination":{"total":1,"page":1,"pageSize":50}}}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	adapter := NewOOEEXAdapter(&siteconnectiondomain.Connection{BaseURL: server.URL + "/api/v1", ApiSecret: "hb_live_test"})
	categories, err := adapter.ListCategories(context.Background())
	if err != nil || !categories.Supported || len(categories.Categories) != 1 {
		t.Fatalf("ListCategories = %#v, %v", categories, err)
	}
	products, err := adapter.ListProducts(context.Background(), ListProductsOpts{Page: 1, PageSize: 50, CategoryID: categories.Categories[0].ID})
	if err != nil || products.Total != 1 || len(products.Items) != 1 {
		t.Fatalf("ListProducts = %#v, %v", products, err)
	}
	product := products.Items[0]
	if product.ExternalRef != "product-uuid" || product.ID == 0 || product.CategoryID != categories.Categories[0].ID || product.Title["zh-CN"] != "老 Gmail 账号" {
		t.Fatalf("product identity or localized fields lost: %#v", product)
	}
	if len(product.SKUs) != 1 || product.SKUs[0].ExternalRef != "product-uuid" || product.SKUs[0].StockQuantity != 13 || product.PriceAmount != "2.5" {
		t.Fatalf("product SKU mapping incorrect: %#v", product.SKUs)
	}
}

func TestOOEEXAdapterCreatesIdempotentOrderAndGetsDeliveredKeys(t *testing.T) {
	var orderID string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "hb_live_test" {
			t.Errorf("missing OOEEX API key")
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/products/product-uuid":
			_, _ = w.Write([]byte(`{"product":{"id":"product-uuid","title":"Gmail account","price":"2.50","currency":"USD","stock":20}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/orders":
			if r.Header.Get("Idempotency-Key") != "purchase-trace-123" {
				t.Errorf("Idempotency-Key = %q", r.Header.Get("Idempotency-Key"))
			}
			var body struct {
				Items []struct {
					ProductID string `json:"productId"`
					Quantity  int    `json:"quantity"`
				} `json:"items"`
				MaxTotal json.Number `json:"maxTotal"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode order request: %v", err)
			}
			if len(body.Items) != 1 || body.Items[0].ProductID != "product-uuid" || body.Items[0].Quantity != 3 || body.MaxTotal.String() != "7.50" {
				t.Errorf("unexpected order body: %+v", body)
			}
			orderID = "order-uuid"
			_, _ = w.Write([]byte(`{"data":{"id":"order-uuid","status":"processing","total":7.5,"currency":"USD"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/orders/order-uuid/keys":
			_, _ = w.Write([]byte(`{"data":{"keys":[{"id":"key-1","value":"user@example.test----password"},"simple-key"]}}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	adapter := NewOOEEXAdapter(&siteconnectiondomain.Connection{BaseURL: server.URL, ApiSecret: "hb_live_test"})
	created, err := adapter.CreateOrder(context.Background(), CreateUpstreamOrderReq{
		ProductRef: "product-uuid", Quantity: 3, TraceID: "purchase-trace-123", DownstreamOrderNo: "LOCAL-123",
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if !created.OK || created.OrderID != 0 || created.OrderNo != orderID || created.Status != "delivered" {
		t.Fatalf("unexpected created order: %#v", created)
	}
	if created.Fulfillment == nil || created.Fulfillment.Payload != "user@example.test----password\nsimple-key" {
		t.Fatalf("keys not delivered: %#v", created.Fulfillment)
	}
}

func TestOOEEXAdapterPollsStringOrderReference(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/orders/order-uuid/keys" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	adapter := NewOOEEXAdapter(&siteconnectiondomain.Connection{BaseURL: server.URL, ApiSecret: "hb_live_test"})
	detail, err := adapter.GetOrderByRef(context.Background(), "order-uuid")
	if err != nil || detail.OrderNo != "order-uuid" || detail.Status != "processing" || detail.Fulfillment != nil {
		t.Fatalf("GetOrderByRef = %#v, %v", detail, err)
	}
}

func TestOOEEXClientDoesNotLeakAPIKeyAcrossRedirect(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		http.Redirect(w, r, "https://example.invalid/collect", http.StatusFound)
	}))
	defer server.Close()

	client := NewOOEEXClient(server.URL, "hb_live_test")
	_, err := client.Request(context.Background(), http.MethodGet, "balance", nil, nil, "")
	if err == nil || !called || !strings.Contains(err.Error(), "302") {
		t.Fatalf("redirect should be rejected before following: err=%v called=%v", err, called)
	}
}

func TestOOEEXAdapterReturnsSafePurchaseRejectionsWithoutRetrying(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/products/product-uuid":
			_, _ = w.Write([]byte(`{"id":"product-uuid","title":"account","price":3.25,"currency":"USD","stock":4}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/orders":
			w.WriteHeader(http.StatusPaymentRequired)
			_, _ = w.Write([]byte(`{"error":{"code":"spend_limit_exceeded","message":"daily limit reached"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	adapter := NewOOEEXAdapter(&siteconnectiondomain.Connection{BaseURL: server.URL, ApiSecret: "hb_live_test"})
	result, err := adapter.CreateOrder(context.Background(), CreateUpstreamOrderReq{
		ProductRef: "product-uuid", Quantity: 1, TraceID: "purchase-trace-124",
	})
	if err != nil {
		t.Fatalf("CreateOrder returned transport error for a definitive rejection: %v", err)
	}
	if result == nil || result.OK || result.ErrorCode != "spend_limit_exceeded" || result.ErrorMessage != "daily limit reached" {
		t.Fatalf("unexpected OOEEX rejection: %#v", result)
	}
}

func TestOOEEXStableIDFitsJavaScriptSafeInteger(t *testing.T) {
	const maxSafeInteger = uint(1<<53 - 1)
	id := ooeexStableID("3c1113ec-2f3a-4b6a-88b7-123456789abc")
	if id == 0 || id > maxSafeInteger {
		t.Fatalf("OOEEX synthetic ID is not JavaScript-safe: %d", id)
	}
}
