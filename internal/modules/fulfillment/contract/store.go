package contract

import fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"

// Store 是交付记录持久化端口。
type Store interface {
	Create(fulfillment *fulfillmentdomain.Fulfillment) error
	GetByOrderID(orderID uint) (*fulfillmentdomain.Fulfillment, error)
	FindByOrderIDForUpdate(orderID uint) (*fulfillmentdomain.Fulfillment, bool, error)
	CreateDeliveryLink(link *fulfillmentdomain.DeliveryLink) error
	GetDeliveryLinkByToken(token string) (*fulfillmentdomain.DeliveryLink, error)
	UpdatePayload(fulfillmentID uint, payload string) error
}
