package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/shopspring/decimal"
)

const ooeexResponseLimit = 32 << 20

var ooeexProductRefs sync.Map

// OOEEXClient calls OOEEX's buyer API. The API key is kept in the encrypted
// site-connection secret and is never sent to the browser.
type OOEEXClient struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewOOEEXClient(baseURL, apiKey string) *OOEEXClient {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if !strings.HasSuffix(baseURL, "/api/v1") {
		baseURL += "/api/v1"
	}
	return &OOEEXClient{
		baseURL: baseURL,
		apiKey:  strings.TrimSpace(apiKey),
		client: &http.Client{
			Timeout: 45 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *OOEEXClient) Request(ctx context.Context, method, endpoint string, query url.Values, payload []byte, idempotencyKey string) ([]byte, error) {
	if c == nil || c.apiKey == "" {
		return nil, errors.New("OOEEX API key is not configured")
	}
	endpoint = "/" + strings.TrimLeft(endpoint, "/")
	requestURL := c.baseURL + endpoint
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}
	var body io.Reader
	if len(payload) > 0 {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OOEEX request failed: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, ooeexResponseLimit+1))
	if err != nil {
		return nil, fmt.Errorf("read OOEEX response: %w", err)
	}
	if len(data) > ooeexResponseLimit {
		return nil, fmt.Errorf("OOEEX response exceeds %d bytes", ooeexResponseLimit)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, &ooeexHTTPError{status: resp.StatusCode, body: strings.TrimSpace(string(data))}
	}
	return data, nil
}

type ooeexHTTPError struct {
	status int
	body   string
}

func (e *ooeexHTTPError) Error() string {
	message := e.body
	if len(message) > 512 {
		message = message[:512]
	}
	if message == "" {
		return fmt.Sprintf("OOEEX returned HTTP %d", e.status)
	}
	return fmt.Sprintf("OOEEX returned HTTP %d: %s", e.status, message)
}

// OOEEXAdapter maps UUID listings and delivered keys into the common catalog
// and procurement contracts used by the storefront.
type OOEEXAdapter struct{ client *OOEEXClient }

var _ Adapter = (*OOEEXAdapter)(nil)
var _ ProductRefAdapter = (*OOEEXAdapter)(nil)
var _ OrderRefAdapter = (*OOEEXAdapter)(nil)

func NewOOEEXAdapter(conn *siteconnectiondomain.Connection) *OOEEXAdapter {
	return &OOEEXAdapter{client: NewOOEEXClient(conn.BaseURL, conn.ApiSecret)}
}

func (a *OOEEXAdapter) Ping(ctx context.Context) (*PingResult, error) {
	body, err := a.client.Request(ctx, http.MethodGet, "balance", nil, nil, "")
	if err != nil {
		return nil, err
	}
	root, err := ooeexObject(body)
	if err != nil {
		return nil, fmt.Errorf("decode OOEEX balance: %w", err)
	}
	root = ooeexUnwrapObject(root)
	balance := ooeexString(root, "balance", "availableBalance", "available_balance", "amount")
	currency := ooeexString(root, "currency", "currencyCode", "currency_code")
	if currency == "" {
		currency = "USD"
	}
	if balance == "" {
		return nil, errors.New("OOEEX balance response did not include a balance")
	}
	return &PingResult{SiteName: "OOEEX", Balance: balance, Currency: currency}, nil
}

func (a *OOEEXAdapter) ListCategories(ctx context.Context) (*CategoryListResult, error) {
	body, err := a.client.Request(ctx, http.MethodGet, "collections", nil, nil, "")
	if err != nil {
		return nil, err
	}
	rows, err := ooeexRows(body, "collections", "items", "results")
	if err != nil {
		return nil, fmt.Errorf("decode OOEEX collections: %w", err)
	}
	categories := make([]UpstreamCategory, 0, len(rows))
	for _, row := range rows {
		ref := ooeexString(row, "id", "collectionId", "collection_id", "uuid", "slug", "alias")
		if ref == "" {
			continue
		}
		name := ooeexLocalized(row, "name", "title", "label")
		if len(name) == 0 {
			name = jsonmap.JSON{"zh-CN": ref, "zh-TW": ref, "en-US": ref}
		}
		slug := ooeexString(row, "slug", "alias", "handle")
		if slug == "" {
			slug = ref
		}
		categories = append(categories, UpstreamCategory{
			ID: ooeexStableID(ref), Slug: slug, Name: name,
			SortOrder: int(ooeexInt(row, "sortOrder", "sort_order", "position")),
		})
	}
	return &CategoryListResult{Supported: true, Categories: categories, ProductCategoryFilter: true}, nil
}

func (a *OOEEXAdapter) ListProducts(ctx context.Context, opts ListProductsOpts) (*ProductListResult, error) {
	page := opts.Page
	if page < 1 {
		page = 1
	}
	pageSize := opts.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}
	query := make(url.Values)
	query.Set("page", strconv.Itoa(page))
	query.Set("pageSize", strconv.Itoa(pageSize))
	if opts.CategoryID > 0 {
		categories, err := a.ListCategories(ctx)
		if err != nil {
			return nil, err
		}
		matched := ""
		for _, category := range categories.Categories {
			if category.ID == opts.CategoryID {
				matched = category.Slug
				break
			}
		}
		if matched == "" {
			return &ProductListResult{Items: []UpstreamProduct{}, Page: page, PageSize: pageSize}, nil
		}
		query.Set("collection", matched)
	}
	body, err := a.client.Request(ctx, http.MethodGet, "products", query, nil, "")
	if err != nil {
		return nil, err
	}
	rows, err := ooeexRows(body, "products", "listings", "items", "results")
	if err != nil {
		return nil, fmt.Errorf("decode OOEEX products: %w", err)
	}
	items := make([]UpstreamProduct, 0, len(rows))
	search := strings.ToLower(strings.TrimSpace(opts.Search))
	for _, row := range rows {
		product, mapErr := mapOOEEXProduct(row)
		if mapErr != nil {
			return nil, mapErr
		}
		if search != "" && !strings.Contains(strings.ToLower(product.ExternalRef+" "+ooeexLocalizedName(product.Title)), search) {
			continue
		}
		items = append(items, *product)
		ooeexProductRefs.Store(ooeexProductCacheKey(a.client.baseURL, product.ID), product.ExternalRef)
	}
	total := ooeexFindTotal(body, len(items))
	if search != "" {
		total = len(items)
	}
	responsePage := ooeexFindInt(body, page, "page", "currentPage", "current_page")
	responsePageSize := ooeexFindInt(body, pageSize, "pageSize", "page_size", "perPage", "per_page")
	return &ProductListResult{Total: total, Items: items, Page: responsePage, PageSize: responsePageSize}, nil
}

func (a *OOEEXAdapter) GetProduct(ctx context.Context, productID uint) (*UpstreamProduct, error) {
	if productID == 0 {
		return nil, ErrUpstreamProductDeleted
	}
	if cached, ok := ooeexProductRefs.Load(ooeexProductCacheKey(a.client.baseURL, productID)); ok {
		if productRef, valid := cached.(string); valid && productRef != "" {
			return a.GetProductByRef(ctx, productRef)
		}
	}
	// The shared catalog uses numeric IDs, while OOEEX listing IDs are UUIDs.
	// Resolve the stable numeric projection from the paginated listing and then
	// fetch the authoritative detail by its original string ID.
	for page := 1; page <= 100; page++ {
		result, err := a.ListProducts(ctx, ListProductsOpts{Page: page, PageSize: 100})
		if err != nil {
			return nil, err
		}
		for _, product := range result.Items {
			if product.ID == productID {
				return a.GetProductByRef(ctx, product.ExternalRef)
			}
		}
		if len(result.Items) < result.PageSize || page*result.PageSize >= result.Total {
			break
		}
	}
	return nil, ErrUpstreamProductDeleted
}

func (a *OOEEXAdapter) GetProductByRef(ctx context.Context, productRef string) (*UpstreamProduct, error) {
	productRef = strings.TrimSpace(productRef)
	if productRef == "" || len(productRef) > 100 || strings.ContainsAny(productRef, "/\\?#") {
		return nil, ErrUpstreamProductDeleted
	}
	body, err := a.client.Request(ctx, http.MethodGet, "products/"+url.PathEscape(productRef), nil, nil, "")
	if err != nil {
		if ooeexStatus(err) == http.StatusNotFound {
			return nil, ErrUpstreamProductDeleted
		}
		return nil, err
	}
	row, err := ooeexObject(body)
	if err != nil {
		return nil, fmt.Errorf("decode OOEEX product detail: %w", err)
	}
	row = ooeexUnwrapObject(row)
	product, err := mapOOEEXProduct(row)
	if err != nil {
		return nil, err
	}
	if product.ExternalRef != productRef {
		return nil, ErrUpstreamProductDeleted
	}
	ooeexProductRefs.Store(ooeexProductCacheKey(a.client.baseURL, product.ID), product.ExternalRef)
	return product, nil
}

func (a *OOEEXAdapter) CreateOrder(ctx context.Context, req CreateUpstreamOrderReq) (*CreateUpstreamOrderResp, error) {
	productRef := strings.TrimSpace(req.ProductRef)
	if productRef == "" || req.Quantity < 1 || req.Quantity > 1000 {
		return &CreateUpstreamOrderResp{OK: false, ErrorCode: "invalid_order", ErrorMessage: "OOEEX product reference or quantity is invalid"}, nil
	}
	idempotencyKey := strings.TrimSpace(req.TraceID)
	if idempotencyKey == "" {
		idempotencyKey = strings.TrimSpace(req.DownstreamOrderNo)
	}
	if idempotencyKey == "" {
		return &CreateUpstreamOrderResp{OK: false, ErrorCode: "invalid_order", ErrorMessage: "stable idempotency key is required"}, nil
	}
	product, err := a.GetProductByRef(ctx, productRef)
	if err != nil {
		return nil, fmt.Errorf("load OOEEX product before purchase: %w", err)
	}
	unitPrice, err := decimal.NewFromString(product.PriceAmount)
	if err != nil || !unitPrice.GreaterThan(decimal.Zero) {
		return nil, errors.New("OOEEX product has an invalid price")
	}
	maxTotal := unitPrice.Mul(decimal.NewFromInt(int64(req.Quantity))).RoundUp(2)
	payload, err := json.Marshal(map[string]interface{}{
		"items":    []map[string]interface{}{{"productId": productRef, "quantity": req.Quantity}},
		"maxTotal": json.RawMessage(maxTotal.StringFixed(2)),
	})
	if err != nil {
		return nil, fmt.Errorf("encode OOEEX order: %w", err)
	}
	body, err := a.client.Request(ctx, http.MethodPost, "orders", nil, payload, idempotencyKey)
	if err != nil {
		if rejected := ooeexOrderRejection(err); rejected != nil {
			return rejected, nil
		}
		return nil, err
	}
	order, err := ooeexObject(body)
	if err != nil {
		return nil, fmt.Errorf("decode OOEEX order: %w", err)
	}
	order = ooeexUnwrapObject(order)
	orderRef := ooeexOrderRef(order)
	if orderRef == "" {
		return nil, errors.New("OOEEX order response did not include an order ID")
	}
	amount := ooeexString(order, "total", "amount", "totalAmount", "total_amount")
	if amount == "" {
		amount = maxTotal.StringFixed(2)
	}
	status := ooeexString(order, "status", "state")
	// Order creation is already charged at this point. If the delivery endpoint
	// is temporarily unavailable, persist the order reference and let the normal
	// procurement poller retrieve the keys instead of retrying the purchase.
	fulfillment, _ := a.fetchOrderKeys(ctx, orderRef)
	if fulfillment != nil {
		status = "delivered"
	} else if status == "" {
		status = "accepted"
	}
	return &CreateUpstreamOrderResp{
		OK: true, OrderNo: orderRef, Status: status, Amount: amount,
		Currency:    firstNonEmpty(ooeexString(order, "currency", "currencyCode", "currency_code"), "USD"),
		Fulfillment: fulfillment,
	}, nil
}

func (a *OOEEXAdapter) GetOrder(ctx context.Context, orderID uint) (*UpstreamOrderDetail, error) {
	return nil, errors.New("OOEEX orders require their UUID reference")
}

func (a *OOEEXAdapter) GetOrderByRef(ctx context.Context, orderRef string) (*UpstreamOrderDetail, error) {
	orderRef = strings.TrimSpace(orderRef)
	if orderRef == "" || len(orderRef) > 100 || strings.ContainsAny(orderRef, "/\\?#") {
		return nil, errors.New("invalid OOEEX order reference")
	}
	fulfillment, err := a.fetchOrderKeys(ctx, orderRef)
	if err != nil {
		return nil, err
	}
	status := "processing"
	if fulfillment != nil {
		status = "delivered"
	}
	return &UpstreamOrderDetail{OrderNo: orderRef, Status: status, Currency: "USD", Fulfillment: fulfillment}, nil
}

func (a *OOEEXAdapter) CancelOrder(context.Context, uint) error {
	return ErrUpstreamCancelNotAllowed
}

func (a *OOEEXAdapter) DownloadImage(context.Context, string) (string, error) {
	return "", errors.New("OOEEX image download is not supported; original URL is retained")
}

func ooeexOrderRejection(err error) *CreateUpstreamOrderResp {
	var upstreamErr *ooeexHTTPError
	if !errors.As(err, &upstreamErr) || (upstreamErr.status != http.StatusPaymentRequired && upstreamErr.status != http.StatusConflict) {
		return nil
	}
	var response map[string]json.RawMessage
	_ = json.Unmarshal([]byte(upstreamErr.body), &response)
	if nested := ooeexObjectField(response, "error"); nested != nil {
		response = nested
	}
	code := ooeexString(response, "code", "errorCode", "error_code")
	message := ooeexString(response, "message", "errorMessage", "error_message")
	if upstreamErr.status == http.StatusPaymentRequired && code == "" {
		code = "spend_limit_exceeded"
	}
	if upstreamErr.status == http.StatusConflict && code == "" {
		code = "max_total_exceeded"
	}
	if message == "" {
		message = upstreamErr.Error()
	}
	return &CreateUpstreamOrderResp{OK: false, ErrorCode: code, ErrorMessage: message}
}

func (a *OOEEXAdapter) fetchOrderKeys(ctx context.Context, orderRef string) (*UpstreamFulfillment, error) {
	body, err := a.client.Request(ctx, http.MethodGet, "orders/"+url.PathEscape(orderRef)+"/keys", nil, nil, "")
	if err != nil {
		// The documented key endpoint is also the only documented delivery status
		// endpoint. A not-yet-available order may have no key resource yet.
		if ooeexStatus(err) == http.StatusNotFound {
			return nil, nil
		}
		return nil, err
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, nil
	}
	keys, err := ooeexDeliveredKeys(body)
	if err != nil {
		return nil, fmt.Errorf("decode OOEEX delivered keys: %w", err)
	}
	if len(keys) == 0 {
		return nil, nil
	}
	return &UpstreamFulfillment{
		Type: "auto", Status: "delivered", Payload: strings.Join(keys, "\n"),
		DeliveryData: jsonmap.JSON{"keys": keys, "allow_downloads": true}, DeliveredAt: timePointer(time.Now().UTC()),
	}, nil
}

func mapOOEEXProduct(raw map[string]json.RawMessage) (*UpstreamProduct, error) {
	row := ooeexUnwrapObject(raw)
	ref := ooeexString(row, "productId", "product_id", "uuid", "id")
	if ref == "" {
		return nil, errors.New("OOEEX product response did not include a product ID")
	}
	price := ooeexMoney(row, "price", "priceUsd", "price_usd", "unitPrice", "unit_price", "priceAmount", "price_amount")
	if price == "" {
		return nil, fmt.Errorf("OOEEX product %s did not include a unit price", ref)
	}
	name := ooeexLocalized(row, "title", "name", "label")
	if len(name) == 0 {
		name = jsonmap.JSON{"zh-CN": ref, "zh-TW": ref, "en-US": ref}
	}
	collection := ooeexObjectField(row, "collection")
	collectionRef := ooeexString(row, "collectionId", "collection_id")
	if collectionRef == "" && collection != nil {
		collectionRef = ooeexString(collection, "id", "uuid", "slug", "alias")
	}
	if collectionRef == "" {
		collectionRef = ooeexString(row, "collection")
	}
	categoryID := uint(0)
	if collectionRef != "" && collectionRef != "null" {
		categoryID = ooeexStableID(collectionRef)
	}
	stock := int(ooeexInt(row, "availableQuantity", "available_quantity", "quantityAvailable", "quantity_available", "stockQuantity", "stock_quantity", "stock", "inventory"))
	if !ooeexHasAny(row, "availableQuantity", "available_quantity", "quantityAvailable", "quantity_available", "stockQuantity", "stock_quantity", "stock", "inventory") {
		stock = -1 // OOEEX listing responses may omit stock; the order endpoint remains authoritative.
	}
	active := true
	if value, ok := ooeexBool(row, "isActive", "is_active", "active"); ok {
		active = value
	}
	if state := strings.ToLower(ooeexString(row, "status", "state")); state != "" {
		active = active && state != "inactive" && state != "disabled" && state != "sold_out" && state != "sold-out"
	}
	images := ooeexStrings(row, "images", "imageUrls", "image_urls", "photos")
	currency := firstNonEmpty(ooeexString(row, "currency", "currencyCode", "currency_code"), "USD")
	stockStatus := stockStatusFor(stock)
	if stock < 0 {
		stockStatus = "in_stock"
	}
	product := &UpstreamProduct{
		ID: ooeexStableID(ref), ExternalRef: ref,
		Slug:  firstNonEmpty(ooeexString(row, "slug", "alias"), "ooeex-"+stableSlug(ref)),
		Title: name, Description: ooeexLocalized(row, "description", "summary"), Content: ooeexLocalized(row, "content", "details"),
		Images: images, Tags: ooeexStrings(row, "tags", "platforms"), PriceAmount: price, Currency: currency,
		FulfillmentType: "auto", IsActive: active, CategoryID: categoryID, UpdatedAt: time.Now().UTC(),
		SKUs: []UpstreamSKU{{
			ID: ooeexStableID("sku:" + ref), ExternalRef: ref, SKUCode: productdomain.DefaultSKUCode,
			SpecValues: jsonmap.JSON{}, PriceAmount: price, StockStatus: stockStatus,
			StockQuantity: stock, IsActive: active,
		}},
	}
	return product, nil
}

func ooeexImageURLs(raw json.RawMessage) []string {
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		var value string
		if json.Unmarshal(item, &value) == nil {
			if strings.TrimSpace(value) != "" {
				out = append(out, strings.TrimSpace(value))
			}
			continue
		}
		var object map[string]json.RawMessage
		if json.Unmarshal(item, &object) == nil {
			if value := ooeexString(object, "url", "src", "imageUrl", "image_url"); value != "" {
				out = append(out, value)
			}
		}
	}
	return out
}

func ooeexObject(data []byte) (map[string]json.RawMessage, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err == nil && object != nil {
		return object, nil
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(data, &rows); err == nil {
		return map[string]json.RawMessage{"items": mustMarshalRaw(rows)}, nil
	}
	return nil, errors.New("response is not a JSON object or array")
}

func ooeexUnwrapObject(object map[string]json.RawMessage) map[string]json.RawMessage {
	for depth := 0; depth < 4; depth++ {
		var nested map[string]json.RawMessage
		for _, key := range []string{"data", "product", "order", "result"} {
			if nested = ooeexObjectField(object, key); nested != nil {
				break
			}
		}
		if nested == nil {
			return object
		}
		object = nested
	}
	return object
}

func ooeexRows(data []byte, names ...string) ([]map[string]json.RawMessage, error) {
	root, err := ooeexObject(data)
	if err != nil {
		return nil, err
	}
	for depth := 0; depth < 4; depth++ {
		if rows := ooeexRaw(root, names...); len(rows) > 0 {
			decoded, ok := ooeexDecodeRows(rows)
			if ok {
				return decoded, nil
			}
		}
		nestedRaw := ooeexRaw(root, "data", "result")
		if len(nestedRaw) == 0 {
			break
		}
		if decoded, ok := ooeexDecodeRows(nestedRaw); ok {
			return decoded, nil
		}
		var nested map[string]json.RawMessage
		if json.Unmarshal(nestedRaw, &nested) != nil || nested == nil {
			break
		}
		root = nested
	}
	return nil, errors.New("response did not include a recognized list")
}

func ooeexDecodeRows(raw json.RawMessage) ([]map[string]json.RawMessage, bool) {
	var rawRows []json.RawMessage
	if err := json.Unmarshal(raw, &rawRows); err != nil {
		return nil, false
	}
	out := make([]map[string]json.RawMessage, 0, len(rawRows))
	for _, rawRow := range rawRows {
		var row map[string]json.RawMessage
		if json.Unmarshal(rawRow, &row) == nil && row != nil {
			out = append(out, row)
		}
	}
	return out, true
}

func ooeexDeliveredKeys(data []byte) ([]string, error) {
	root, err := ooeexObject(data)
	if err != nil {
		return nil, err
	}
	for depth := 0; depth < 4; depth++ {
		if raw := ooeexRaw(root, "keys", "deliveredKeys", "delivered_keys", "productKeys", "product_keys", "items"); len(raw) > 0 {
			var rows []json.RawMessage
			if err := json.Unmarshal(raw, &rows); err != nil {
				return nil, errors.New("keys field is not an array")
			}
			keys := make([]string, 0, len(rows))
			for _, item := range rows {
				var value string
				if json.Unmarshal(item, &value) == nil {
					if strings.TrimSpace(value) != "" {
						keys = append(keys, value)
					}
					continue
				}
				var object map[string]json.RawMessage
				if json.Unmarshal(item, &object) != nil || object == nil {
					continue
				}
				value = ooeexString(object, "key", "value", "content", "text", "credential", "secret", "productKey", "product_key")
				if value == "" {
					compact, marshalErr := json.Marshal(object)
					if marshalErr != nil {
						return nil, marshalErr
					}
					value = string(compact)
				}
				keys = append(keys, value)
			}
			return keys, nil
		}
		nested := ooeexObjectField(root, "data", "order", "result")
		if nested == nil {
			break
		}
		root = nested
	}
	return nil, nil
}

func ooeexFindInt(data []byte, fallback int, names ...string) int {
	root, err := ooeexObject(data)
	if err != nil {
		return fallback
	}
	for depth := 0; depth < 4; depth++ {
		if ooeexHasAny(root, names...) {
			value := ooeexInt(root, names...)
			if value > 0 {
				return int(value)
			}
		}
		root = ooeexObjectField(root, "pagination", "meta", "data", "result")
		if root == nil {
			break
		}
	}
	return fallback
}

func ooeexOrderRef(object map[string]json.RawMessage) string {
	var first string
	for _, field := range []string{"orderId", "order_id", "uuid", "id"} {
		value := ooeexString(object, field)
		if value == "" {
			continue
		}
		if first == "" {
			first = value
		}
		if len(value) == 36 && strings.Count(value, "-") == 4 {
			return value
		}
	}
	return first
}

func ooeexFindTotal(data []byte, fallback int) int {
	root, err := ooeexObject(data)
	if err != nil {
		return fallback
	}
	for depth := 0; depth < 3; depth++ {
		if total := ooeexInt(root, "total", "totalCount", "total_count", "count"); total >= 0 && ooeexHasAny(root, "total", "totalCount", "total_count", "count") {
			return int(total)
		}
		root = ooeexObjectField(root, "pagination", "meta", "data", "result")
		if root == nil {
			break
		}
	}
	return fallback
}

func ooeexRaw(object map[string]json.RawMessage, names ...string) json.RawMessage {
	for _, name := range names {
		wanted := ooeexNormalizeKey(name)
		for key, value := range object {
			if ooeexNormalizeKey(key) == wanted {
				return value
			}
		}
	}
	return nil
}

func ooeexObjectField(object map[string]json.RawMessage, names ...string) map[string]json.RawMessage {
	raw := ooeexRaw(object, names...)
	if len(raw) == 0 {
		return nil
	}
	var nested map[string]json.RawMessage
	if json.Unmarshal(raw, &nested) != nil || nested == nil {
		return nil
	}
	return nested
}

func ooeexString(object map[string]json.RawMessage, names ...string) string {
	raw := ooeexRaw(object, names...)
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return strings.TrimSpace(value)
	}
	var number json.Number
	if json.Unmarshal(raw, &number) == nil {
		return number.String()
	}
	return ""
}

func ooeexMoney(object map[string]json.RawMessage, names ...string) string {
	raw := ooeexRaw(object, names...)
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var nested map[string]json.RawMessage
	if json.Unmarshal(raw, &nested) == nil && nested != nil {
		return ooeexString(nested, "amount", "value", "usd")
	}
	return ooeexString(object, names...)
}

func ooeexInt(object map[string]json.RawMessage, names ...string) int64 {
	value := ooeexString(object, names...)
	if value == "" {
		return 0
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err == nil {
		return parsed
	}
	decimalValue, err := decimal.NewFromString(value)
	if err != nil {
		return 0
	}
	return decimalValue.IntPart()
}

func ooeexBool(object map[string]json.RawMessage, names ...string) (bool, bool) {
	raw := ooeexRaw(object, names...)
	if len(raw) == 0 || string(raw) == "null" {
		return false, false
	}
	var value bool
	if json.Unmarshal(raw, &value) == nil {
		return value, true
	}
	return false, false
}

func ooeexHasAny(object map[string]json.RawMessage, names ...string) bool {
	return len(ooeexRaw(object, names...)) > 0
}

func ooeexStrings(object map[string]json.RawMessage, names ...string) []string {
	raw := ooeexRaw(object, names...)
	if len(raw) == 0 {
		return nil
	}
	var values []string
	if json.Unmarshal(raw, &values) == nil {
		return values
	}
	return ooeexImageURLs(raw)
}

func ooeexLocalized(object map[string]json.RawMessage, names ...string) jsonmap.JSON {
	raw := ooeexRaw(object, names...)
	if len(raw) == 0 || string(raw) == "null" {
		return jsonmap.JSON{}
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		text = strings.TrimSpace(text)
		if text == "" {
			return jsonmap.JSON{}
		}
		return jsonmap.JSON{"zh-CN": text, "zh-TW": text, "en-US": text}
	}
	var values map[string]interface{}
	if json.Unmarshal(raw, &values) != nil {
		return jsonmap.JSON{}
	}
	out := jsonmap.JSON{}
	for source, target := range map[string]string{"zh": "zh-CN", "zh-CN": "zh-CN", "zh-TW": "zh-TW", "tw": "zh-TW", "en": "en-US", "en-US": "en-US"} {
		if value, ok := values[source]; ok && strings.TrimSpace(fmt.Sprint(value)) != "" {
			out[target] = value
		}
	}
	if len(out) == 0 {
		return jsonmap.JSON{}
	}
	if out["zh-TW"] == nil {
		out["zh-TW"] = out["zh-CN"]
	}
	if out["zh-CN"] == nil {
		out["zh-CN"] = out["zh-TW"]
	}
	if out["en-US"] == nil {
		out["en-US"] = out["zh-CN"]
	}
	return out
}

func ooeexStatus(err error) int {
	var upstreamErr *ooeexHTTPError
	if errors.As(err, &upstreamErr) {
		return upstreamErr.status
	}
	return 0
}

func mustMarshalRaw(value interface{}) json.RawMessage {
	data, _ := json.Marshal(value)
	return data
}

func ooeexNormalizeKey(value string) string {
	value = strings.ToLower(value)
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(value)
}

func ooeexProductCacheKey(baseURL string, id uint) string {
	return baseURL + "|" + strconv.FormatUint(uint64(id), 10)
}

func ooeexStableID(ref string) uint {
	// Admin/browser identifiers travel through JavaScript numbers, so keep this
	// deterministic projection within Number.MAX_SAFE_INTEGER.
	const jsSafeMask uint64 = (1 << 53) - 1
	value := stableExternalID(ref) & uint(jsSafeMask)
	if value == 0 {
		return 1
	}
	return value
}

func stableSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

func ooeexLocalizedName(name jsonmap.JSON) string {
	for _, key := range []string{"en-US", "zh-CN", "zh-TW"} {
		if value := strings.TrimSpace(fmt.Sprint(name[key])); value != "" && value != "<nil>" {
			return value
		}
	}
	return ""
}

func timePointer(value time.Time) *time.Time { return &value }
