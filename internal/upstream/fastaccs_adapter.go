package upstream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

// FastAccsAdapter adapts Fast accs' string product codes and account orders to
// the common upstream mapping/procurement contracts.
type FastAccsAdapter struct{ client *FastAccsClient }

func NewFastAccsAdapter(conn *siteconnectiondomain.Connection) *FastAccsAdapter {
	return &FastAccsAdapter{client: NewFastAccsClient(conn.BaseURL, conn.ApiSecret)}
}

func (a *FastAccsAdapter) Ping(ctx context.Context) (*PingResult, error) {
	body, _, err := a.client.Request(ctx, http.MethodGet, "balance", nil, nil)
	if err != nil {
		return nil, err
	}
	var response struct {
		Balance  json.Number `json:"balance"`
		Currency string      `json:"currency"`
	}
	if err := decodeJSON(body, &response); err != nil {
		return nil, fmt.Errorf("decode Fast accs balance: %w", err)
	}
	return &PingResult{SiteName: "Fast accs", Balance: response.Balance.String(), Currency: response.Currency}, nil
}

func (a *FastAccsAdapter) ListCategories(context.Context) (*CategoryListResult, error) {
	return &CategoryListResult{Supported: false, Categories: []UpstreamCategory{}}, nil
}

func (a *FastAccsAdapter) ListProducts(ctx context.Context, opts ListProductsOpts) (*ProductListResult, error) {
	body, _, err := a.client.Request(ctx, http.MethodGet, "products", nil, nil)
	if err != nil {
		return nil, err
	}
	products, err := decodeFastAccsProducts(body)
	if err != nil {
		return nil, err
	}
	items := make([]UpstreamProduct, 0, len(products))
	search := strings.ToLower(strings.TrimSpace(opts.Search))
	for _, product := range products {
		converted := mapFastAccsProduct(product)
		if search != "" && !strings.Contains(strings.ToLower(product.ID+" "+product.Position+" "+localizedName(product.Name)), search) {
			continue
		}
		items = append(items, *converted)
	}
	total := len(items)
	page, pageSize := opts.Page, opts.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 1000
	}
	start := (page - 1) * pageSize
	if start >= len(items) {
		items = []UpstreamProduct{}
	} else {
		end := start + pageSize
		if end > len(items) {
			end = len(items)
		}
		items = items[start:end]
	}
	return &ProductListResult{Total: total, Items: items, Page: page, PageSize: pageSize, IncludesInactive: true}, nil
}

func (a *FastAccsAdapter) GetProduct(ctx context.Context, productID uint) (*UpstreamProduct, error) {
	products, err := a.ListProducts(ctx, ListProductsOpts{Page: 1, PageSize: 1000, IncludeInactive: true})
	if err != nil {
		return nil, err
	}
	for i := range products.Items {
		if products.Items[i].ID == productID {
			return &products.Items[i], nil
		}
	}
	return nil, ErrUpstreamProductDeleted
}

func (a *FastAccsAdapter) GetProductByRef(ctx context.Context, productRef string) (*UpstreamProduct, error) {
	productRef = strings.TrimSpace(productRef)
	if productRef == "" || len(productRef) > 80 || strings.ContainsAny(productRef, "/\\?#") {
		return nil, ErrUpstreamProductDeleted
	}
	body, _, err := a.client.Request(ctx, http.MethodGet, "products/"+url.PathEscape(productRef), nil, nil)
	if err != nil {
		return nil, err
	}
	product, err := decodeFastAccsProduct(body)
	if err != nil {
		return nil, err
	}
	if product.ID != productRef {
		return nil, ErrUpstreamProductDeleted
	}
	return mapFastAccsProduct(product), nil
}

func (a *FastAccsAdapter) CreateOrder(ctx context.Context, req CreateUpstreamOrderReq) (*CreateUpstreamOrderResp, error) {
	productRef := strings.TrimSpace(req.ProductRef)
	if productRef == "" || len(productRef) > 80 || strings.ContainsAny(productRef, "/\\?#") || req.Quantity < 1 || req.Quantity > 1000 {
		return &CreateUpstreamOrderResp{OK: false, ErrorCode: "invalid_order", ErrorMessage: "Fast accs product reference or quantity is invalid"}, nil
	}
	clientOrderID := strings.TrimSpace(req.DownstreamOrderNo)
	if clientOrderID == "" {
		clientOrderID = strings.TrimSpace(req.TraceID)
	}
	if clientOrderID == "" {
		return &CreateUpstreamOrderResp{OK: false, ErrorCode: "invalid_order", ErrorMessage: "downstream order number is required"}, nil
	}

	quotePayload, _ := json.Marshal(map[string]interface{}{
		"items": []map[string]interface{}{{"product": productRef, "quantity": req.Quantity}},
	})
	quoteBody, _, err := a.client.Request(ctx, http.MethodPost, "quote", nil, quotePayload)
	if err != nil {
		return nil, err
	}
	var quote struct {
		Total       json.RawMessage `json:"total"`
		EnoughStock bool            `json:"enough_stock"`
	}
	if err := decodeJSON(quoteBody, &quote); err != nil {
		return nil, fmt.Errorf("decode Fast accs quote: %w", err)
	}
	if len(quote.Total) == 0 || !json.Valid(quote.Total) {
		return nil, errors.New("Fast accs quote did not return a valid total")
	}
	quotedAmount, err := decimal.NewFromString(numberText(quote.Total))
	if err != nil || quotedAmount.IsNegative() {
		return nil, errors.New("Fast accs quote returned an invalid total")
	}
	if !quote.EnoughStock {
		return &CreateUpstreamOrderResp{OK: false, ErrorCode: "insufficient_stock", ErrorMessage: "Fast accs stock is insufficient"}, nil
	}

	orderPayload, _ := json.Marshal(struct {
		Product       string          `json:"product"`
		Quantity      int             `json:"quantity"`
		ClientOrderID string          `json:"client_order_id"`
		ExpectedTotal json.RawMessage `json:"expected_total"`
		AllowPartial  bool            `json:"allow_partial"`
	}{productRef, req.Quantity, clientOrderID, json.RawMessage(quotedAmount.String()), false})
	orderBody, _, err := a.client.Request(ctx, http.MethodPost, "orders", nil, orderPayload)
	if err != nil {
		return nil, err
	}
	var order fastAccsOrder
	if err := decodeJSON(orderBody, &order); err != nil {
		return nil, fmt.Errorf("decode Fast accs order: %w", err)
	}
	// Fast accs may return only the order status for a ready response. Fetch the
	// documented expanded order once so we never mark an account order delivered
	// locally without the account rows needed to create the buyer delivery links.
	if mapFastAccsOrderStatus(order.Status) == "delivered" && len(order.Accounts) == 0 {
		if order.ID == 0 {
			return nil, errors.New("Fast accs ready order did not return an order ID or account data")
		}
		expanded, fetchErr := a.fetchOrder(ctx, order.ID)
		if fetchErr != nil {
			return nil, fetchErr
		}
		order = *expanded
	}
	result := &CreateUpstreamOrderResp{
		OK: order.Status != "failed" && order.Status != "canceled" && order.Status != "", OrderID: order.ID,
		OrderNo: clientOrderID, Status: mapFastAccsOrderStatus(order.Status), Amount: numberText(order.Total), Currency: "USD",
	}
	if !result.OK {
		result.ErrorCode = firstNonEmpty(order.ErrorCode, "upstream_order_failed")
		result.ErrorMessage = firstNonEmpty(order.Error, result.ErrorCode)
		return result, nil
	}
	if result.Status == "delivered" {
		if len(order.Accounts) == 0 {
			return nil, errors.New("Fast accs ready order did not return account delivery data")
		}
		result.Fulfillment = fastAccsFulfillment(order.Accounts)
	}
	return result, nil
}

func (a *FastAccsAdapter) GetOrder(ctx context.Context, orderID uint) (*UpstreamOrderDetail, error) {
	order, err := a.fetchOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	result := &UpstreamOrderDetail{
		OrderID: order.ID, OrderNo: order.ClientOrderID, Status: mapFastAccsOrderStatus(order.Status),
		Amount: numberText(order.Total), Currency: "USD",
	}
	if result.Status == "delivered" {
		if len(order.Accounts) == 0 {
			return nil, errors.New("Fast accs ready order did not return account delivery data")
		}
		result.Fulfillment = fastAccsFulfillment(order.Accounts)
	}
	return result, nil
}

func (a *FastAccsAdapter) fetchOrder(ctx context.Context, orderID uint) (*fastAccsOrder, error) {
	if orderID == 0 {
		return nil, errors.New("Fast accs order ID is invalid")
	}
	endpoint := "orders/" + strconv.FormatUint(uint64(orderID), 10)
	body, _, err := a.client.Request(ctx, http.MethodGet, endpoint, nil, nil)
	if err != nil {
		return nil, err
	}
	var order fastAccsOrder
	if err := decodeJSON(body, &order); err != nil {
		return nil, fmt.Errorf("decode Fast accs order detail: %w", err)
	}
	if order.ID != 0 && order.ID != orderID {
		return nil, errors.New("Fast accs returned a different order ID")
	}
	if mapFastAccsOrderStatus(order.Status) == "delivered" && len(order.Accounts) == 0 {
		query := url.Values{"include": []string{"sessions"}}
		expandedBody, _, expandedErr := a.client.Request(ctx, http.MethodGet, endpoint, query, nil)
		if expandedErr != nil {
			return nil, expandedErr
		}
		var expanded fastAccsOrder
		if err := decodeJSON(expandedBody, &expanded); err != nil {
			return nil, fmt.Errorf("decode expanded Fast accs order detail: %w", err)
		}
		if expanded.ID != 0 && expanded.ID != orderID {
			return nil, errors.New("Fast accs returned a different expanded order ID")
		}
		if expanded.Status != "" {
			order.Status = expanded.Status
		}
		if expanded.ClientOrderID != "" {
			order.ClientOrderID = expanded.ClientOrderID
		}
		if len(expanded.Total) > 0 {
			order.Total = expanded.Total
		}
		order.Accounts = expanded.Accounts
	}
	if mapFastAccsOrderStatus(order.Status) == "delivered" && len(order.Accounts) == 0 {
		return nil, errors.New("Fast accs ready order did not return account delivery data")
	}
	return &order, nil
}

func (a *FastAccsAdapter) CancelOrder(context.Context, uint) error {
	return ErrUpstreamCancelNotAllowed
}
func (a *FastAccsAdapter) DownloadImage(context.Context, string) (string, error) { return "", nil }

type fastAccsCatalogResponse struct {
	Products []fastAccsProduct `json:"products"`
	Items    []fastAccsProduct `json:"items"`
	Product  *fastAccsProduct  `json:"product"`
}

type fastAccsProduct struct {
	ID        string          `json:"id"`
	Position  string          `json:"position"`
	Name      jsonmap.JSON    `json:"name"`
	PhoneCode string          `json:"phone_code"`
	Stock     int             `json:"stock"`
	Price     json.RawMessage `json:"price"`
	Currency  string          `json:"currency"`
	Tiers     []struct {
		From  int             `json:"from"`
		Price json.RawMessage `json:"price"`
	} `json:"tiers"`
	AgeDays     int      `json:"age_days"`
	Trust       bool     `json:"trust"`
	PremiumDays *int     `json:"premium_days"`
	Has2FA      bool     `json:"has_2fa"`
	Formats     []string `json:"formats"`
}

type fastAccsOrder struct {
	ID            uint            `json:"id"`
	ClientOrderID string          `json:"client_order_id"`
	Status        string          `json:"status"`
	Count         int             `json:"count"`
	Total         json.RawMessage `json:"total"`
	ErrorCode     string          `json:"error_code"`
	Error         string          `json:"error"`
	Accounts      []jsonmap.JSON  `json:"accounts"`
}

func decodeFastAccsProducts(body []byte) ([]fastAccsProduct, error) {
	var response fastAccsCatalogResponse
	if err := decodeJSON(body, &response); err != nil {
		return nil, fmt.Errorf("decode Fast accs product catalog: %w", err)
	}
	if response.Products != nil {
		return response.Products, nil
	}
	return response.Items, nil
}

func decodeFastAccsProduct(body []byte) (fastAccsProduct, error) {
	var response fastAccsCatalogResponse
	if err := decodeJSON(body, &response); err != nil {
		return fastAccsProduct{}, fmt.Errorf("decode Fast accs product: %w", err)
	}
	if response.Product != nil {
		return *response.Product, nil
	}
	var product fastAccsProduct
	if err := decodeJSON(body, &product); err != nil {
		return fastAccsProduct{}, fmt.Errorf("decode Fast accs product: %w", err)
	}
	return product, nil
}

func mapFastAccsProduct(source fastAccsProduct) *UpstreamProduct {
	ref := strings.TrimSpace(source.ID)
	price := numberText(source.Price)
	if price == "" {
		price = "0"
	}
	stock := source.Stock
	if stock < 0 {
		stock = 0
	}
	name := jsonmap.JSON{}
	for _, lang := range []struct{ src, dst string }{{"zh", "zh-CN"}, {"zh", "zh-TW"}, {"en", "en-US"}} {
		if value, ok := source.Name[lang.src]; ok && strings.TrimSpace(fmt.Sprint(value)) != "" {
			name[lang.dst] = value
		}
	}
	fallback := firstNonEmpty(source.Position, ref)
	if name["zh-CN"] == nil {
		name["zh-CN"] = fallback
	}
	if name["zh-TW"] == nil {
		name["zh-TW"] = name["zh-CN"]
	}
	if name["en-US"] == nil {
		name["en-US"] = fallback
	}
	phoneCode := fastAccsPhoneCode(source)
	if phoneCode != "" {
		for _, locale := range []string{"zh-CN", "zh-TW", "en-US"} {
			if title, ok := name[locale].(string); ok {
				name[locale] = appendFastAccsPhoneCode(title, phoneCode)
			}
		}
	}
	product := &UpstreamProduct{
		ID: stableExternalID(ref), ExternalRef: ref, PhoneCode: phoneCode, Slug: "fast-" + ref, Title: name,
		Description: jsonmap.JSON{}, Content: jsonmap.JSON{}, Images: []string{}, Tags: []string{},
		PriceAmount: price, Currency: firstNonEmpty(source.Currency, "USD"), FulfillmentType: "auto",
		IsActive: true, SKUs: []UpstreamSKU{{
			ID: stableExternalID(ref), ExternalRef: ref, SKUCode: productdomain.DefaultSKUCode,
			SpecValues: jsonmap.JSON{}, PriceAmount: price, StockStatus: stockStatusFor(stock),
			StockQuantity: stock, IsActive: true,
		}}, UpdatedAt: time.Now().UTC(),
	}
	for _, tier := range source.Tiers {
		if tier.From < 1 {
			continue
		}
		tierPrice := numberText(tier.Price)
		amount, err := decimal.NewFromString(tierPrice)
		if err != nil || !amount.GreaterThan(decimal.Zero) {
			continue
		}
		product.WholesalePrices = append(product.WholesalePrices, productdomain.WholesalePriceTier{
			MinQuantity: tier.From, UnitPrice: money.FromDecimal(amount),
		})
	}
	return product
}

func fastAccsPhoneCode(source fastAccsProduct) string {
	if code := normalizeFastAccsPhoneCode(source.PhoneCode); code != "" {
		return code
	}
	return leadingFastAccsPhoneCode(source.Position)
}

func normalizeFastAccsPhoneCode(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "+") {
		if isPhoneCodeDigits(raw[1:]) {
			return raw
		}
		return ""
	}
	if isPhoneCodeDigits(raw) {
		return "+" + raw
	}
	return ""
}

func leadingFastAccsPhoneCode(position string) string {
	position = strings.TrimSpace(position)
	if !strings.HasPrefix(position, "+") {
		return ""
	}
	end := 1
	for end < len(position) && end <= 4 && position[end] >= '0' && position[end] <= '9' {
		end++
	}
	if end == 1 || !isPhoneCodeDigits(position[1:end]) {
		return ""
	}
	return position[:end]
}

func isPhoneCodeDigits(value string) bool {
	if len(value) < 1 || len(value) > 4 {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func appendFastAccsPhoneCode(title, phoneCode string) string {
	title = strings.TrimSpace(title)
	phoneCode = normalizeFastAccsPhoneCode(phoneCode)
	if title == "" || phoneCode == "" || strings.Contains(title, phoneCode) {
		return title
	}
	return strings.TrimSpace(title + " " + phoneCode)
}

func fastAccsFulfillment(accounts []jsonmap.JSON) *UpstreamFulfillment {
	// Store provider IDs as strings. jsonmap.JSON is decoded by the persistence
	// layer into float64, which can render long account IDs in exponent notation
	// and make secure delivery-link creation fail.
	normalizedAccounts := make([]jsonmap.JSON, 0, len(accounts))
	for _, account := range accounts {
		normalized := make(jsonmap.JSON, len(account))
		for key, value := range account {
			normalized[key] = value
		}
		for _, key := range []string{"account_id", "id"} {
			if value, exists := normalized[key]; exists && value != nil {
				text := strings.TrimSpace(fmt.Sprint(value))
				if text != "" && text != "<nil>" {
					normalized[key] = text
				}
			}
		}
		normalizedAccounts = append(normalizedAccounts, normalized)
	}
	data, _ := json.Marshal(map[string]interface{}{"accounts": normalizedAccounts})
	var deliveryData jsonmap.JSON
	_ = json.Unmarshal(data, &deliveryData)
	return &UpstreamFulfillment{
		Type: "auto", Status: "delivered", DeliveryData: deliveryData,
		DeliveredAt: func() *time.Time { now := time.Now().UTC(); return &now }(),
	}
}

func mapFastAccsOrderStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "ready", "delivered", "completed", "fulfilled":
		return "delivered"
	case "failed", "canceled", "cancelled":
		return "failed"
	default:
		return "processing"
	}
}

func stockStatusFor(stock int) string {
	if stock > 0 {
		return "in_stock"
	}
	return "out_of_stock"
}

func stableExternalID(ref string) uint {
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(ref))))
	value := h.Sum64() & 0x7fffffffffffffff
	if value == 0 {
		value = 1
	}
	return uint(value)
}

func numberText(value json.RawMessage) string {
	if len(value) == 0 || string(value) == "null" {
		return ""
	}
	var text string
	if err := json.Unmarshal(value, &text); err == nil {
		return strings.TrimSpace(text)
	}
	var number json.Number
	if err := json.Unmarshal(value, &number); err == nil {
		return number.String()
	}
	return strings.TrimSpace(string(value))
}

func localizedName(names jsonmap.JSON) string {
	for _, key := range []string{"en-US", "en", "zh-CN", "zh", "ru"} {
		if name, ok := names[key]; ok && strings.TrimSpace(fmt.Sprint(name)) != "" {
			return fmt.Sprint(name)
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func decodeJSON(body []byte, target interface{}) error {
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber()
	return decoder.Decode(target)
}
