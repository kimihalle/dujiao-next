package presenter

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

func newMoney(value string) money.Amount {
	return money.FromDecimal(decimal.RequireFromString(value))
}

func TestOrderDetailOmitsSensitiveFields(t *testing.T) {
	now := time.Now()
	couponID := uint(10)
	promotionID := uint(20)
	affiliateID := uint(30)
	memberLevelID := uint(5)

	order := &orderdomain.Order{
		ID:                 1,
		OrderNo:            "ORD-001",
		UserID:             99,
		GuestEmail:         "guest@test.com",
		GuestPassword:      "secret123",
		Status:             "paid",
		Currency:           "CNY",
		TotalAmount:        newMoney("100.00"),
		ClientIP:           "192.168.1.1",
		AffiliateProfileID: &affiliateID,
		AffiliateCode:      "AFF-SECRET",
		CouponID:           &couponID,
		PromotionID:        &promotionID,
		MemberLevelID:      &memberLevelID,
		CreatedAt:          now,
		UpdatedAt:          now,
		Items: []orderdomain.OrderItem{
			{
				ID:                 1,
				OrderID:            1,
				ProductID:          5,
				SKUID:              10,
				TitleJSON:          jsonmap.JSON{"zh-CN": "商品A"},
				CostPrice:          newMoney("50.00"),
				OriginalUnitPrice:  newMoney("120.00"),
				UnitPrice:          newMoney("100.00"),
				OriginalTotalPrice: newMoney("120.00"),
				TotalPrice:         newMoney("100.00"),
				Quantity:           1,
				FulfillmentType:    "upstream",
			},
		},
		Fulfillment: &fulfillmentdomain.Fulfillment{
			ID:     1,
			Type:   "upstream",
			Status: "delivered",
		},
	}

	detail := NewOrderDetail(order)
	if detail.Fulfillment == nil || detail.Fulfillment.Type != "auto" {
		t.Fatalf("upstream procurement should be shown as automatic delivery: %+v", detail.Fulfillment)
	}
	data, err := json.Marshal(detail)
	if err != nil {
		t.Fatal(err)
	}
	jsonStr := string(data)

	// 敏感字段不应出现
	sensitiveFields := []string{
		"client_ip", "affiliate_profile_id", "affiliate_code",
		"coupon_id", "promotion_id", "member_level_id",
		"user_id", "guest_password", "updated_at",
		"cost_price", "order_id", "product_id", "sku_id",
		"delivered_by", "parent_id",
	}
	for _, field := range sensitiveFields {
		if strings.Contains(jsonStr, `"`+field+`"`) {
			t.Errorf("sensitive field %q should not appear in JSON", field)
		}
	}

	// 公开字段应存在
	publicFields := []string{
		"order_no", "total_amount", "status", "currency",
		"guest_email", "original_unit_price", "unit_price",
		"original_total_price", "fulfillment_type",
	}
	for _, field := range publicFields {
		if !strings.Contains(jsonStr, `"`+field+`"`) {
			t.Errorf("public field %q should appear in JSON", field)
		}
	}

	if !strings.Contains(jsonStr, `"auto"`) || strings.Contains(jsonStr, `"upstream"`) {
		t.Error("public order should show automatic delivery without exposing upstream procurement")
	}
	if len(detail.Items) != 1 || detail.Items[0].FulfillmentType != "auto" {
		t.Fatalf("order item fulfillment should be automatic, got %+v", detail.Items)
	}
}

func TestOrderDetailHidesInstructionsBeforePayment(t *testing.T) {
	instructions := jsonmap.JSON{"zh-CN": "账号使用方法：…"}
	mkOrder := func(paidAt *time.Time) *orderdomain.Order {
		return &orderdomain.Order{
			ID:          42,
			OrderNo:     "ORD-INST",
			Status:      "pending_payment",
			Currency:    "CNY",
			TotalAmount: newMoney("9.90"),
			PaidAt:      paidAt,
			Items: []orderdomain.OrderItem{
				{
					ID:               1,
					ProductID:        5,
					SKUID:            10,
					TitleJSON:        jsonmap.JSON{"zh-CN": "商品A"},
					InstructionsJSON: instructions,
					FulfillmentType:  "auto",
				},
			},
		}
	}

	// 未付款：instructions 必须被屏蔽
	unpaid := NewOrderDetail(mkOrder(nil))
	if unpaid.Items[0].Instructions != nil {
		t.Fatalf("unpaid order must not expose instructions, got %v", unpaid.Items[0].Instructions)
	}

	// 已付款：instructions 正常返回
	now := time.Now()
	paid := NewOrderDetail(mkOrder(&now))
	if paid.Items[0].Instructions == nil {
		t.Fatal("paid order should expose instructions")
	}
	if got := paid.Items[0].Instructions["zh-CN"]; got != "账号使用方法：…" {
		t.Fatalf("instructions mismatch: %v", got)
	}

	// Summary 路径永远不应包含 instructions
	summary := NewOrderSummary(mkOrder(&now))
	if summary.Items[0].Instructions != nil {
		t.Fatal("order summary must never expose instructions")
	}
}

func TestOrderSummaryOmitsSensitiveFields(t *testing.T) {
	order := &orderdomain.Order{
		ID:                      1,
		OrderNo:                 "ORD-002",
		UserID:                  99,
		ClientIP:                "10.0.0.1",
		AffiliateCode:           "AFF-X",
		Status:                  "pending",
		Currency:                "USD",
		DiscountAmount:          newMoney("5.00"),
		MemberDiscountAmount:    newMoney("2.00"),
		PromotionDiscountAmount: newMoney("3.00"),
		TotalAmount:             newMoney("50.00"),
		CreatedAt:               time.Now(),
	}

	summary := NewOrderSummary(order)
	data, _ := json.Marshal(summary)
	jsonStr := string(data)

	if strings.Contains(jsonStr, `"client_ip"`) {
		t.Error("client_ip should not appear in summary")
	}
	if strings.Contains(jsonStr, `"user_id"`) {
		t.Error("user_id should not appear in summary")
	}
	if summary.OrderNo != "ORD-002" {
		t.Errorf("expected order_no=ORD-002, got %s", summary.OrderNo)
	}
	if summary.DiscountAmount.String() != "5.00" {
		t.Errorf("expected discount_amount=5.00, got %s", summary.DiscountAmount.String())
	}
	if summary.MemberDiscountAmount.String() != "2.00" {
		t.Errorf("expected member_discount_amount=2.00, got %s", summary.MemberDiscountAmount.String())
	}
	if summary.PromotionDiscountAmount.String() != "3.00" {
		t.Errorf("expected promotion_discount_amount=3.00, got %s", summary.PromotionDiscountAmount.String())
	}
}

func TestNewOrderDetailTruncated(t *testing.T) {
	lines := make([]string, 200)
	for i := range lines {
		lines[i] = "line"
	}
	order := &orderdomain.Order{
		ID:      1,
		OrderNo: "ORD-003",
		Status:  "delivered",
		Fulfillment: &fulfillmentdomain.Fulfillment{
			ID:      1,
			Type:    "auto",
			Status:  "delivered",
			Payload: strings.Join(lines, "\n"),
		},
	}

	detail := NewOrderDetailTruncated(order)
	if detail.Fulfillment == nil {
		t.Fatal("expected fulfillment")
	}
	if detail.Fulfillment.PayloadLineCount != 200 {
		t.Errorf("expected 200 lines, got %d", detail.Fulfillment.PayloadLineCount)
	}
	resultLines := strings.Split(detail.Fulfillment.Payload, "\n")
	if len(resultLines) != fulfillmentdomain.PayloadMaxPreviewLines {
		t.Errorf("expected truncated to %d lines, got %d", fulfillmentdomain.PayloadMaxPreviewLines, len(resultLines))
	}
}

func TestNewOrderDetailNilSafety(t *testing.T) {
	order := &orderdomain.Order{
		ID:      1,
		OrderNo: "ORD-NIL",
		Status:  "pending",
	}
	detail := NewOrderDetail(order)
	if detail.Fulfillment != nil {
		t.Error("expected nil fulfillment")
	}
	if detail.Items != nil {
		t.Error("expected nil items")
	}
}

func TestNewOrderDetailTruncatedKeepsBlockedFulfillmentVisible(t *testing.T) {
	lines := make([]string, fulfillmentdomain.PayloadMaxPreviewLines+25)
	for i := range lines {
		lines[i] = "line"
	}
	order := &orderdomain.Order{
		OrderNo: "ORD-BLOCKED",
		Items:   []orderdomain.OrderItem{{BlockTXTDownload: true}},
		Fulfillment: &fulfillmentdomain.Fulfillment{
			Status:  "delivered",
			Payload: strings.Join(lines, "\n"),
		},
	}

	detail := NewOrderDetailTruncated(order)
	if detail.Fulfillment == nil || !detail.Fulfillment.DownloadBlocked {
		t.Fatal("expected blocked fulfillment")
	}
	if got := strings.Count(detail.Fulfillment.Payload, "\n") + 1; got != len(lines) {
		t.Fatalf("blocked fulfillment should stay visible, got %d lines want %d", got, len(lines))
	}
}

func TestOrderBlocksTXTDownloadIncludesChildren(t *testing.T) {
	order := &orderdomain.Order{
		Children: []orderdomain.Order{{Items: []orderdomain.OrderItem{{BlockTXTDownload: true}}}},
	}
	if !order.BlocksTXTDownload() {
		t.Fatal("expected child download policy to block parent download")
	}
}

func TestOrderDetailExtractsDeliveryLinkWithoutSensitiveURLData(t *testing.T) {
	order := &orderdomain.Order{
		OrderNo: "ORD-DELIVERY",
		Status:  "delivered",
		Items: []orderdomain.OrderItem{{
			FulfillmentType: "upstream",
		}},
		Fulfillment: &fulfillmentdomain.Fulfillment{
			Type:    "upstream",
			Status:  "delivered",
			Payload: "15500000000----/2fa/36a05c4e-5386-49de-abde-ebf9b15e284a",
			LogisticsJSON: jsonmap.JSON{
				"accounts": []interface{}{map[string]interface{}{
					"account_id": "123",
					"phone":      "15500000000",
					"twofa":      "secret-twofa",
				}},
				"note": "safe note",
			},
		},
	}

	detail := NewOrderDetail(order)
	if detail.Fulfillment == nil || detail.Fulfillment.Type != "auto" || len(detail.Items) != 1 || detail.Items[0].FulfillmentType != "auto" {
		t.Fatalf("upstream delivery must be exposed as automatic delivery: %+v", detail)
	}
	if len(detail.DeliveryLinks) != 1 || detail.DeliveryLinks[0].URL != "/2fa/36a05c4e-5386-49de-abde-ebf9b15e284a" {
		t.Fatalf("unexpected delivery links: %#v", detail.DeliveryLinks)
	}
	if detail.DeliveryPending {
		t.Fatal("delivered order with a link must not be pending")
	}
	deliveryData, err := json.Marshal(detail.Fulfillment.DeliveryData)
	if err != nil {
		t.Fatal(err)
	}
	deliveryDataJSON := string(deliveryData)
	for _, sensitive := range []string{"15500000000", "secret-twofa", "\"account_id\""} {
		if strings.Contains(deliveryDataJSON, sensitive) {
			t.Errorf("sensitive delivery data %q should not appear in public delivery_data", sensitive)
		}
	}
	data, err := json.Marshal(detail)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/2fa/36a05c4e-5386-49de-abde-ebf9b15e284a") {
		t.Fatal("safe delivery URL should appear in public order response")
	}
}
