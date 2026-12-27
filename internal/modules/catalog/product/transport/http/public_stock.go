package producthttp

import (
	"strings"

	mappingdomain "github.com/dujiao-next/internal/modules/catalog/mapping/domain"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"

	"github.com/dujiao-next/internal/constants"
	domaincatalog "github.com/dujiao-next/internal/modules/catalog"
)

func (h *PublicHandler) decorateProductStock(product *productdomain.Product, item *publicProductView) {
	if product == nil || item == nil {
		return
	}

	stockStatus := constants.ProductStockStatusInStock
	manualAvailable := 0

	item.ManualStockAvailable = manualAvailable
	item.AutoStockTotal = 0
	item.AutoStockLocked = 0
	item.AutoStockSold = 0
	item.AutoStockAvailable = 0
	item.StockStatus = stockStatus
	item.IsSoldOut = false

	fulfillmentType := strings.TrimSpace(product.FulfillmentType)
	if fulfillmentType == "" {
		fulfillmentType = constants.FulfillmentTypeManual
	}

	// upstream 类型：根据 SKU 映射中的上游库存判断
	if fulfillmentType == constants.FulfillmentTypeUpstream {
		h.decorateUpstreamStock(product, item)
		return
	}

	if fulfillmentType == constants.FulfillmentTypeManual {
		hasActiveSKU := false
		hasUnlimitedSKU := false
		skuRemaining := 0
		for _, sku := range product.SKUs {
			if !sku.IsActive {
				continue
			}
			hasActiveSKU = true
			if sku.ManualStockTotal == constants.ManualStockUnlimited {
				hasUnlimitedSKU = true
				continue
			}
			if sku.ManualStockTotal > 0 {
				skuRemaining += sku.ManualStockTotal
			}
		}
		if hasActiveSKU {
			if hasUnlimitedSKU {
				item.ManualStockAvailable = constants.ManualStockUnlimited
				item.StockStatus = constants.ProductStockStatusUnlimited
				item.IsSoldOut = false
				return
			}
			manualAvailable = skuRemaining
		} else if product.ManualStockTotal == constants.ManualStockUnlimited {
			item.ManualStockAvailable = constants.ManualStockUnlimited
			item.StockStatus = constants.ProductStockStatusUnlimited
			item.IsSoldOut = false
			return
		} else {
			manualAvailable = product.ManualStockTotal
			if manualAvailable < 0 {
				manualAvailable = 0
			}
		}
		item.ManualStockAvailable = manualAvailable
		item.StockStatus = domaincatalog.StorefrontStockPolicy().Status(int64(manualAvailable))
		item.IsSoldOut = item.StockStatus == constants.ProductStockStatusOutOfStock
		return
	}

	autoAvailable := int64(0)
	autoTotal := int64(0)
	autoLocked := int64(0)
	autoSold := int64(0)
	for _, sku := range product.SKUs {
		if !sku.IsActive {
			continue
		}
		autoAvailable += sku.AutoStockAvailable
		autoTotal += sku.AutoStockTotal
		autoLocked += sku.AutoStockLocked
		autoSold += sku.AutoStockSold
	}
	item.AutoStockAvailable = autoAvailable
	item.AutoStockTotal = autoTotal
	item.AutoStockLocked = autoLocked
	item.AutoStockSold = autoSold

	item.StockStatus = domaincatalog.StorefrontStockPolicy().Status(autoAvailable)
	item.IsSoldOut = item.StockStatus == constants.ProductStockStatusOutOfStock
}

// decorateUpstreamStock 根据 SKU 映射的上游库存信息填充商品及 SKU 级库存状态
func (h *PublicHandler) decorateUpstreamStock(product *productdomain.Product, item *publicProductView) {
	// 通过本地商品 ID 查找 product mapping
	mapping, err := h.mappings.GetByLocalProductID(product.ID)
	if err != nil || mapping == nil {
		// 没有上游映射就不能安全采购，必须显示无库存，不能把它误售成手动发货。
		item.Product.FulfillmentType = constants.FulfillmentTypeUpstream
		item.StockStatus = constants.ProductStockStatusOutOfStock
		item.IsSoldOut = true
		return
	}

	// 本站付款后会自动创建上游采购单，因此前台显示“上游代采”，
	// 不把供应商侧的交付方式误标成本站的手动发货。
	item.Product.FulfillmentType = constants.FulfillmentTypeUpstream

	// 获取该映射下的所有 SKU 映射
	skuMappings, err := h.skuMappings.ListByProductMapping(mapping.ID)
	if err != nil || len(skuMappings) == 0 {
		item.StockStatus = constants.ProductStockStatusOutOfStock
		item.IsSoldOut = true
		return
	}

	// 按本地 SKU ID 索引映射
	skuMappingByLocal := make(map[uint]*mappingdomain.SKUMapping, len(skuMappings))
	for i := range skuMappings {
		skuMappingByLocal[skuMappings[i].LocalSKUID] = &skuMappings[i]
	}

	// 填充每个 SKU 的上游库存，同时汇总商品级状态
	hasUnlimited := false
	totalStock := 0
	hasActiveMapping := false

	for i := range item.Product.SKUs {
		sku := &item.Product.SKUs[i]
		sm, ok := skuMappingByLocal[sku.ID]
		if !ok || !sm.UpstreamIsActive {
			sku.UpstreamStock = 0
			continue
		}
		hasActiveMapping = true
		sku.UpstreamStock = sm.UpstreamStock

		if sm.UpstreamStock == -1 {
			sku.AutoStockAvailable = -1
		} else {
			sku.AutoStockAvailable = int64(sm.UpstreamStock)
		}

		if sm.UpstreamStock == -1 {
			hasUnlimited = true
		} else {
			totalStock += sm.UpstreamStock
		}
	}

	if !hasActiveMapping {
		item.StockStatus = constants.ProductStockStatusOutOfStock
		item.IsSoldOut = true
		return
	}

	if hasUnlimited {
		item.AutoStockAvailable = -1
		item.StockStatus = constants.ProductStockStatusUnlimited
		item.IsSoldOut = false
		return
	}

	item.AutoStockAvailable = int64(totalStock)

	item.StockStatus = domaincatalog.StorefrontStockPolicy().Status(int64(totalStock))
	item.IsSoldOut = item.StockStatus == constants.ProductStockStatusOutOfStock
}
