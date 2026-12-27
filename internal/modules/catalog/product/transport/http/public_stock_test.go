package producthttp

import (
	"reflect"
	"testing"

	mappingdomain "github.com/dujiao-next/internal/modules/catalog/mapping/domain"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/jsonslice"

	"github.com/dujiao-next/internal/constants"
)

type publicStockMappingReader struct{ mapping *mappingdomain.Mapping }

func (r publicStockMappingReader) GetByLocalProductID(uint) (*mappingdomain.Mapping, error) {
	return r.mapping, nil
}

type publicStockSKUMappingReader struct{ mappings []mappingdomain.SKUMapping }

func (r publicStockSKUMappingReader) ListByProductMapping(uint) ([]mappingdomain.SKUMapping, error) {
	return r.mappings, nil
}

func TestDecorateProductStock_AutoSkipsInactiveSKUs(t *testing.T) {
	h := &PublicHandler{}
	product := &productdomain.Product{
		ID:              1,
		FulfillmentType: constants.FulfillmentTypeAuto,
		SKUs: []productdomain.ProductSKU{
			{
				ID:                 11,
				SKUCode:            productdomain.DefaultSKUCode,
				IsActive:           true,
				AutoStockAvailable: 2,
				AutoStockTotal:     3,
				AutoStockLocked:    1,
				AutoStockSold:      4,
			},
			{
				ID:                 12,
				SKUCode:            "DISABLED",
				IsActive:           false,
				AutoStockAvailable: 100,
				AutoStockTotal:     120,
				AutoStockLocked:    20,
				AutoStockSold:      50,
			},
		},
	}

	item := publicProductView{Product: *product}
	h.decorateProductStock(product, &item)

	if item.AutoStockAvailable != 2 {
		t.Fatalf("expected auto_stock_available=2, got %d", item.AutoStockAvailable)
	}
	if item.AutoStockTotal != 3 {
		t.Fatalf("expected auto_stock_total=3, got %d", item.AutoStockTotal)
	}
	if item.AutoStockLocked != 1 {
		t.Fatalf("expected auto_stock_locked=1, got %d", item.AutoStockLocked)
	}
	if item.AutoStockSold != 4 {
		t.Fatalf("expected auto_stock_sold=4, got %d", item.AutoStockSold)
	}
	if item.IsSoldOut {
		t.Fatalf("expected product not sold out when active sku has stock")
	}
}

func TestDecorateUpstreamStockUsesUpstreamFulfillmentAndLiveQuantity(t *testing.T) {
	h := &PublicHandler{
		mappings: publicStockMappingReader{mapping: &mappingdomain.Mapping{ID: 8, UpstreamFulfillmentType: constants.FulfillmentTypeManual}},
		skuMappings: publicStockSKUMappingReader{mappings: []mappingdomain.SKUMapping{{
			LocalSKUID: 11, UpstreamStock: 17, UpstreamIsActive: true,
		}}},
	}
	product := &productdomain.Product{
		ID: 1, FulfillmentType: constants.FulfillmentTypeUpstream,
		SKUs: []productdomain.ProductSKU{{ID: 11, IsActive: true}},
	}
	item := publicProductView{Product: *product}
	h.decorateUpstreamStock(product, &item)
	if item.Product.FulfillmentType != constants.FulfillmentTypeUpstream {
		t.Fatalf("upstream procurement was mislabeled as %q", item.Product.FulfillmentType)
	}
	if item.AutoStockAvailable != 17 || item.Product.SKUs[0].AutoStockAvailable != 17 || item.IsSoldOut {
		t.Fatalf("upstream stock was not exposed for sale: item=%+v sku=%+v", item, item.Product.SKUs[0])
	}
}

func TestPublicProductResponseStatusModeMasksExactStock(t *testing.T) {
	h := &PublicHandler{}
	product := &productdomain.Product{
		ID:               1,
		FulfillmentType:  constants.FulfillmentTypeManual,
		StockDisplayMode: constants.ProductStockDisplayStatus,
		SKUs: []productdomain.ProductSKU{
			{
				ID:               11,
				SKUCode:          productdomain.DefaultSKUCode,
				IsActive:         true,
				ManualStockTotal: 37,
			},
		},
	}

	resp, err := h.decoratePublicProduct(product, nil)
	if err != nil {
		t.Fatalf("decoratePublicProduct failed: %v", err)
	}

	if resp.StockDisplayMode != constants.ProductStockDisplayStatus {
		t.Fatalf("expected stock_display_mode=status, got %q", resp.StockDisplayMode)
	}
	if !resp.StockQuantityHidden {
		t.Fatalf("expected product stock quantity to be hidden")
	}
	if resp.ManualStockAvailable == 37 {
		t.Fatalf("expected product manual stock to be masked, got exact value %d", resp.ManualStockAvailable)
	}
	if resp.StockDisplay != constants.ProductStockStatusInStock {
		t.Fatalf("expected product stock display in_stock, got %q", resp.StockDisplay)
	}
	if len(resp.SKUs) != 1 {
		t.Fatalf("expected one sku, got %d", len(resp.SKUs))
	}
	sku := resp.SKUs[0]
	if !sku.StockQuantityHidden {
		t.Fatalf("expected sku stock quantity to be hidden")
	}
	if sku.ManualStockTotal == 37 {
		t.Fatalf("expected sku manual stock to be masked, got exact value %d", sku.ManualStockTotal)
	}
	if sku.StockStatus != constants.ProductStockStatusInStock {
		t.Fatalf("expected sku stock status in_stock, got %q", sku.StockStatus)
	}
	if sku.IsSoldOut {
		t.Fatalf("expected sku to remain purchasable")
	}
}

func TestPublicProductResponseRangeModeReturnsBucketOnly(t *testing.T) {
	h := &PublicHandler{}
	product := &productdomain.Product{
		ID:               1,
		FulfillmentType:  constants.FulfillmentTypeManual,
		StockDisplayMode: constants.ProductStockDisplayRange,
		SKUs: []productdomain.ProductSKU{
			{
				ID:               11,
				SKUCode:          productdomain.DefaultSKUCode,
				IsActive:         true,
				ManualStockTotal: 42,
			},
		},
	}

	resp, err := h.decoratePublicProduct(product, nil)
	if err != nil {
		t.Fatalf("decoratePublicProduct failed: %v", err)
	}

	if resp.StockDisplay != constants.ProductStockDisplayRange21To50 {
		t.Fatalf("expected product stock range 21-50, got %q", resp.StockDisplay)
	}
	if resp.StockRangeMin == nil || *resp.StockRangeMin != 21 {
		t.Fatalf("expected range min 21, got %+v", resp.StockRangeMin)
	}
	if resp.StockRangeMax == nil || *resp.StockRangeMax != 50 {
		t.Fatalf("expected range max 50, got %+v", resp.StockRangeMax)
	}
	if resp.ManualStockAvailable == 42 {
		t.Fatalf("expected product manual stock to be masked, got exact value %d", resp.ManualStockAvailable)
	}
	if len(resp.SKUs) != 1 {
		t.Fatalf("expected one sku, got %d", len(resp.SKUs))
	}
	sku := resp.SKUs[0]
	if sku.StockDisplay != constants.ProductStockDisplayRange21To50 {
		t.Fatalf("expected sku stock range 21-50, got %q", sku.StockDisplay)
	}
	if sku.StockRangeMin == nil || *sku.StockRangeMin != 21 {
		t.Fatalf("expected sku range min 21, got %+v", sku.StockRangeMin)
	}
	if sku.StockRangeMax == nil || *sku.StockRangeMax != 50 {
		t.Fatalf("expected sku range max 50, got %+v", sku.StockRangeMax)
	}
	if sku.ManualStockTotal == 42 {
		t.Fatalf("expected sku manual stock to be masked, got exact value %d", sku.ManualStockTotal)
	}
}

func TestPublicProductHidesLegacyFastAccsSourceMetadata(t *testing.T) {
	product := &productdomain.Product{
		Slug: "digital-canada",
		DescriptionJSON: jsonmap.JSON{
			"zh-CN": "Fast accs 商品代码：canada",
		},
		Tags: jsonslice.Strings{"fast-accs", "fast-accs:canada", "账号"},
	}

	if got := publicProductDescription(product); len(got) != 0 {
		t.Fatalf("public description leaked supplier metadata: %#v", got)
	}
	if got, want := publicProductTags(product.Tags), (jsonslice.Strings{"账号"}); !reflect.DeepEqual(got, want) {
		t.Fatalf("public tags = %#v, want %#v", got, want)
	}
}

func TestPublicProductKeepsOrdinaryDescriptionAndTags(t *testing.T) {
	product := &productdomain.Product{
		Slug:            "streaming-account",
		DescriptionJSON: jsonmap.JSON{"zh-CN": "稳定账号，即时发货"},
		Tags:            jsonslice.Strings{"热门", "账号"},
	}

	if got := publicProductDescription(product); !reflect.DeepEqual(got, product.DescriptionJSON) {
		t.Fatalf("public description = %#v, want %#v", got, product.DescriptionJSON)
	}
	if got := publicProductTags(product.Tags); !reflect.DeepEqual(got, product.Tags) {
		t.Fatalf("public tags = %#v, want %#v", got, product.Tags)
	}
}
