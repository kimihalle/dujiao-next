package fulfillmentwiring

import (
	"context"

	"github.com/dujiao-next/internal/app/container"
	fulfillmentapp "github.com/dujiao-next/internal/modules/fulfillment/application"
	fulfillmenttransport "github.com/dujiao-next/internal/modules/fulfillment/transport/http"
	siteconnectionapp "github.com/dujiao-next/internal/modules/siteconnection/application"
)

func NewAdminHandler(c *container.Container) *fulfillmenttransport.AdminHandler {
	return fulfillmenttransport.NewAdminHandler(
		fulfillmentManualCreatorAdapter{svc: c.FulfillmentService},
		fulfillmentAdminOrderAdapter{orders: c.OrderService},
	)
}

// NewPublicHandler 创建无需登录的 UUID 交付接口。
func NewPublicHandler(c *container.Container) *fulfillmenttransport.PublicHandler {
	return fulfillmenttransport.NewPublicHandler(c.FulfillmentService)
}

// NewDeliveryGateway 将站点连接的白名单代理适配为履约模块端口。
func NewDeliveryGateway(service *siteconnectionapp.Service) fulfillmentapp.DeliveryGateway {
	return deliveryGatewayAdapter{service: service}
}

type deliveryGatewayAdapter struct {
	service *siteconnectionapp.Service
}

func (a deliveryGatewayAdapter) Request(ctx context.Context, connectionID uint, action, resourceID string, query map[string]string) ([]byte, string, error) {
	result, err := a.service.FastAccsRequest(ctx, connectionID, siteconnectionapp.FastAccsRequest{
		Action: action, ResourceID: resourceID, Query: query,
	})
	if err != nil {
		return nil, "", err
	}
	return result.Body, result.ContentType, nil
}

// NewDeliveryLinker 将采购完成后的账号交付转换为 UUID 交付链接。
func NewDeliveryLinker(service *fulfillmentapp.Service) procurementDeliveryLinker {
	return procurementDeliveryLinker{service: service}
}

type procurementDeliveryLinker struct {
	service *fulfillmentapp.Service
}

func (a procurementDeliveryLinker) CreateForUpstreamOrder(localOrderID, connectionID, upstreamOrderID uint) error {
	return a.service.CreateDeliveryLinks(localOrderID, connectionID, upstreamOrderID)
}
