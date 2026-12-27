package presenter

import (
	"regexp"
	"strings"
	"time"

	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/jsonslice"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/google/uuid"
)

// OrderSummary 订单列表响应（精简字段）
type OrderSummary struct {
	OrderNo                 string          `json:"order_no"`
	Status                  string          `json:"status"`
	Currency                string          `json:"currency"`
	DiscountAmount          money.Amount    `json:"discount_amount"`
	MemberDiscountAmount    money.Amount    `json:"member_discount_amount"`
	PromotionDiscountAmount money.Amount    `json:"promotion_discount_amount"`
	WholesaleDiscountAmount money.Amount    `json:"wholesale_discount_amount"`
	TotalAmount             money.Amount    `json:"total_amount"`
	CreatedAt               time.Time       `json:"created_at"`
	Items                   []OrderItemResp `json:"items,omitempty"`
	Children                []OrderSummary  `json:"children,omitempty"`
}

// NewOrderSummary 从 orderdomain.Order 构造 OrderSummary
func NewOrderSummary(o *orderdomain.Order) OrderSummary {
	s := OrderSummary{
		OrderNo:                 o.OrderNo,
		Status:                  o.Status,
		Currency:                o.Currency,
		DiscountAmount:          o.DiscountAmount,
		MemberDiscountAmount:    o.MemberDiscountAmount,
		PromotionDiscountAmount: o.PromotionDiscountAmount,
		WholesaleDiscountAmount: o.WholesaleDiscountAmount,
		TotalAmount:             o.TotalAmount,
		CreatedAt:               o.CreatedAt,
	}
	for _, item := range o.Items {
		resp := newOrderItemResp(&item)
		resp.Instructions = nil
		s.Items = append(s.Items, resp)
	}
	for i := range o.Children {
		child := NewOrderSummary(&o.Children[i])
		s.Children = append(s.Children, child)
	}
	return s
}

// NewOrderSummaryList 批量转换订单列表
func NewOrderSummaryList(orders []orderdomain.Order) []OrderSummary {
	result := make([]OrderSummary, 0, len(orders))
	for i := range orders {
		result = append(result, NewOrderSummary(&orders[i]))
	}
	return result
}

// OrderDetail 订单详情响应（完整字段）
type OrderDetail struct {
	OrderNo                  string             `json:"order_no"`
	GuestEmail               string             `json:"guest_email,omitempty"`
	GuestLocale              string             `json:"guest_locale,omitempty"`
	Status                   string             `json:"status"`
	Currency                 string             `json:"currency"`
	OriginalAmount           money.Amount       `json:"original_amount"`
	DiscountAmount           money.Amount       `json:"discount_amount"`
	MemberDiscountAmount     money.Amount       `json:"member_discount_amount"`
	PromotionDiscountAmount  money.Amount       `json:"promotion_discount_amount"`
	WholesaleDiscountAmount  money.Amount       `json:"wholesale_discount_amount"`
	TotalAmount              money.Amount       `json:"total_amount"`
	WalletPaidAmount         money.Amount       `json:"wallet_paid_amount"`
	OnlinePaidAmount         money.Amount       `json:"online_paid_amount"`
	RefundedAmount           money.Amount       `json:"refunded_amount"`
	ExpiresAt                *time.Time         `json:"expires_at"`
	PaidAt                   *time.Time         `json:"paid_at"`
	CanceledAt               *time.Time         `json:"canceled_at"`
	CreatedAt                time.Time          `json:"created_at"`
	AllowedPaymentChannelIDs []uint             `json:"allowed_payment_channel_ids,omitempty"`
	RefundRecords            []OrderRefundResp  `json:"refund_records,omitempty"`
	Items                    []OrderItemResp    `json:"items,omitempty"`
	Fulfillment              *FulfillmentResp   `json:"fulfillment,omitempty"`
	DeliveryLinks            []DeliveryLinkResp `json:"delivery_links,omitempty"`
	DeliveryPending          bool               `json:"delivery_pending,omitempty"`
	Children                 []OrderDetail      `json:"children,omitempty"`
}

// DeliveryLinkResp 是前台订单交付的安全地址。
// 这里只返回随机 UUID 路径，不返回手机号、账号 ID 或上游凭证。
type DeliveryLinkResp struct {
	URL string `json:"url"`
}

// OrderRefundResp 用户侧订单退款记录响应
type OrderRefundResp struct {
	Type      string       `json:"type"`
	Amount    money.Amount `json:"amount"`
	Currency  string       `json:"currency"`
	Remark    string       `json:"remark,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
}

// NewOrderDetail 从 orderdomain.Order 构造 OrderDetail，
// 对用户隐藏上游采购类型，并清除成本价。
func NewOrderDetail(o *orderdomain.Order) OrderDetail {
	d := OrderDetail{
		OrderNo:                 o.OrderNo,
		GuestEmail:              o.GuestEmail,
		GuestLocale:             o.GuestLocale,
		Status:                  o.Status,
		Currency:                o.Currency,
		OriginalAmount:          o.OriginalAmount,
		DiscountAmount:          o.DiscountAmount,
		MemberDiscountAmount:    o.MemberDiscountAmount,
		PromotionDiscountAmount: o.PromotionDiscountAmount,
		WholesaleDiscountAmount: o.WholesaleDiscountAmount,
		TotalAmount:             o.TotalAmount,
		WalletPaidAmount:        o.WalletPaidAmount,
		OnlinePaidAmount:        o.OnlinePaidAmount,
		RefundedAmount:          o.RefundedAmount,
		ExpiresAt:               o.ExpiresAt,
		PaidAt:                  o.PaidAt,
		CanceledAt:              o.CanceledAt,
		CreatedAt:               o.CreatedAt,
	}
	paid := o.PaidAt != nil
	for _, item := range o.Items {
		resp := newOrderItemResp(&item)
		if !paid {
			resp.Instructions = nil
		}
		d.Items = append(d.Items, resp)
	}
	if o.Fulfillment != nil {
		fr := newFulfillmentResp(o.Fulfillment)
		fr.DownloadBlocked = o.BlocksTXTDownload()
		d.Fulfillment = &fr
	}
	d.DeliveryLinks = extractDeliveryLinks(o.Fulfillment)
	d.DeliveryPending = orderHasUpstreamItems(o) && len(d.DeliveryLinks) == 0
	for i := range o.Children {
		d.Children = append(d.Children, NewOrderDetail(&o.Children[i]))
	}
	return d
}

// NewOrderDetailTruncated 同 NewOrderDetail，但额外截断交付内容。
func NewOrderDetailTruncated(o *orderdomain.Order) OrderDetail {
	d := NewOrderDetail(o)
	truncateFulfillment(&d)
	return d
}

func truncateFulfillment(d *OrderDetail) {
	if d.Fulfillment != nil && !d.Fulfillment.DownloadBlocked {
		d.Fulfillment.truncatePayload(fulfillmentdomain.PayloadMaxPreviewLines)
	}
	for i := range d.Children {
		truncateFulfillment(&d.Children[i])
	}
}

// OrderItemResp 订单项响应
type OrderItemResp struct {
	Title                    jsonmap.JSON      `json:"title"`
	SKUSnapshot              jsonmap.JSON      `json:"sku_snapshot"`
	Tags                     jsonslice.Strings `json:"tags"`
	Quantity                 int               `json:"quantity"`
	OriginalUnitPrice        money.Amount      `json:"original_unit_price"`
	UnitPrice                money.Amount      `json:"unit_price"`
	OriginalTotalPrice       money.Amount      `json:"original_total_price"`
	TotalPrice               money.Amount      `json:"total_price"`
	CouponDiscountAmount     money.Amount      `json:"coupon_discount_amount"`
	MemberDiscountAmount     money.Amount      `json:"member_discount_amount"`
	PromotionDiscountAmount  money.Amount      `json:"promotion_discount_amount"`
	WholesaleDiscountAmount  money.Amount      `json:"wholesale_discount_amount"`
	FulfillmentType          string            `json:"fulfillment_type"`
	ManualFormSchemaSnapshot jsonmap.JSON      `json:"manual_form_schema_snapshot"`
	ManualFormSubmission     jsonmap.JSON      `json:"manual_form_submission"`
	// Instructions 交付使用说明（多语言 raw JSON，与 Title 字段契约一致，由前端按 locale 解析）。
	// 仅在订单已付款时填充，未付款订单会在 NewOrderDetail 中置 nil；列表场景（NewOrderSummary）永远为 nil。
	// 注意：渠道 API（channel_order.go）为服务端消费者（如 Telegram Bot），那里返回已按 locale 解析的字符串而非 raw JSON。
	Instructions jsonmap.JSON `json:"instructions,omitempty"`
}

func newOrderItemResp(item *orderdomain.OrderItem) OrderItemResp {
	ft := item.FulfillmentType
	if ft == "upstream" {
		ft = "auto"
	}
	return OrderItemResp{
		Title:                    item.TitleJSON,
		SKUSnapshot:              item.SKUSnapshotJSON,
		Tags:                     item.Tags,
		Quantity:                 item.Quantity,
		OriginalUnitPrice:        item.OriginalUnitPrice,
		UnitPrice:                item.UnitPrice,
		OriginalTotalPrice:       item.OriginalTotalPrice,
		TotalPrice:               item.TotalPrice,
		CouponDiscountAmount:     item.CouponDiscount,
		MemberDiscountAmount:     item.MemberDiscount,
		PromotionDiscountAmount:  item.PromotionDiscount,
		WholesaleDiscountAmount:  item.WholesaleDiscount,
		FulfillmentType:          ft,
		ManualFormSchemaSnapshot: item.ManualFormSchemaSnapshotJSON,
		ManualFormSubmission:     item.ManualFormSubmissionJSON,
		Instructions:             item.InstructionsJSON,
	}
	// 注意：CostPrice 不在 DTO 中，白名单模式天然排除
}

// FulfillmentResp 交付记录响应
type FulfillmentResp struct {
	Type             string       `json:"type"`
	Status           string       `json:"status"`
	Payload          string       `json:"payload"`
	PayloadLineCount int          `json:"payload_line_count"`
	DownloadBlocked  bool         `json:"download_blocked,omitempty"`
	DeliveryPending  bool         `json:"delivery_pending,omitempty"`
	DeliveryData     jsonmap.JSON `json:"delivery_data"`
	DeliveredAt      *time.Time   `json:"delivered_at,omitempty"`
}

func publicFulfillmentType(fulfillmentType string) string {
	if strings.EqualFold(strings.TrimSpace(fulfillmentType), "upstream") {
		return "auto"
	}
	return fulfillmentType
}

func newFulfillmentResp(f *fulfillmentdomain.Fulfillment) FulfillmentResp {
	return FulfillmentResp{
		Type:             publicFulfillmentType(f.Type),
		Status:           f.Status,
		Payload:          f.Payload,
		PayloadLineCount: f.PayloadLineCount,
		DeliveryPending:  strings.EqualFold(f.Type, "upstream") && hasAccountRows(f.LogisticsJSON) && len(extractDeliveryLinks(f)) == 0,
		DeliveryData:     publicDeliveryData(f.LogisticsJSON),
		DeliveredAt:      f.DeliveredAt,
	}
	// 注意：OrderID、DeliveredBy、CreatedAt、UpdatedAt 不在 DTO 中
}

var deliveryLinkPattern = regexp.MustCompile(`/2fa/([0-9a-fA-F-]{36})`)

func extractDeliveryLinks(fulfillment *fulfillmentdomain.Fulfillment) []DeliveryLinkResp {
	if fulfillment == nil || strings.TrimSpace(fulfillment.Payload) == "" {
		return nil
	}
	matches := deliveryLinkPattern.FindAllStringSubmatch(fulfillment.Payload, -1)
	if len(matches) == 0 {
		return nil
	}
	links := make([]DeliveryLinkResp, 0, len(matches))
	seen := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		if len(match) != 2 {
			continue
		}
		token := strings.TrimSpace(match[1])
		if _, err := uuid.Parse(token); err != nil {
			continue
		}
		url := "/2fa/" + token
		if _, ok := seen[url]; ok {
			continue
		}
		seen[url] = struct{}{}
		links = append(links, DeliveryLinkResp{URL: url})
	}
	return links
}

func orderHasUpstreamItems(order *orderdomain.Order) bool {
	if order == nil {
		return false
	}
	for i := range order.Items {
		if strings.EqualFold(strings.TrimSpace(order.Items[i].FulfillmentType), "upstream") {
			return true
		}
	}
	for i := range order.Children {
		if orderHasUpstreamItems(&order.Children[i]) {
			return true
		}
	}
	return false
}

func hasAccountRows(data jsonmap.JSON) bool {
	for _, key := range []string{"accounts", "items"} {
		value, ok := data[key]
		if !ok || value == nil {
			continue
		}
		switch rows := value.(type) {
		case []interface{}:
			return len(rows) > 0
		case []map[string]interface{}:
			return len(rows) > 0
		case []jsonmap.JSON:
			return len(rows) > 0
		}
	}
	return false
}

var privateDeliveryKeys = map[string]struct{}{
	"phone": {}, "mobile": {}, "number": {}, "account_id": {}, "id": {},
	"twofa": {}, "two_fa": {}, "2fa": {}, "api_key": {}, "api_secret": {},
	"secret": {}, "code": {}, "login_code": {}, "login_code_value": {},
}

func publicDeliveryData(data jsonmap.JSON) jsonmap.JSON {
	if data == nil {
		return nil
	}
	value := sanitizeDeliveryValue(map[string]interface{}(data))
	result, ok := value.(map[string]interface{})
	if !ok || len(result) == 0 {
		return nil
	}
	return jsonmap.JSON(result)
}

func sanitizeDeliveryValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			if _, private := privateDeliveryKeys[strings.ToLower(strings.TrimSpace(key))]; private {
				continue
			}
			result[key] = sanitizeDeliveryValue(item)
		}
		return result
	case jsonmap.JSON:
		return sanitizeDeliveryValue(map[string]interface{}(typed))
	case []interface{}:
		result := make([]interface{}, 0, len(typed))
		for _, item := range typed {
			result = append(result, sanitizeDeliveryValue(item))
		}
		return result
	case []map[string]interface{}:
		result := make([]interface{}, 0, len(typed))
		for _, item := range typed {
			result = append(result, sanitizeDeliveryValue(item))
		}
		return result
	case []jsonmap.JSON:
		result := make([]interface{}, 0, len(typed))
		for _, item := range typed {
			result = append(result, sanitizeDeliveryValue(item))
		}
		return result
	default:
		return value
	}
}

func (fr *FulfillmentResp) truncatePayload(maxLines int) {
	if fr.Payload == "" {
		return
	}
	// 仅在线查看时没有下载入口，不能把第 101 行之后的内容丢掉。
	fr.PayloadLineCount = strings.Count(fr.Payload, "\n") + 1
	if !fr.DownloadBlocked && fr.PayloadLineCount > maxLines {
		lines := strings.SplitN(fr.Payload, "\n", maxLines+1)
		fr.Payload = strings.Join(lines[:maxLines], "\n")
	}
}
