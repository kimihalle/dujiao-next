package fulfillmenthttp

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes 注册后台交付路由。
func RegisterAdminRoutes(authorized gin.IRoutes, handler *AdminHandler) {
	if authorized == nil || handler == nil {
		panic("fulfillment admin routes: required dependency is nil")
	}
	authorized.GET("/orders/:id/fulfillment/download", handler.AdminDownloadFulfillment)
	authorized.POST("/fulfillments", handler.AdminCreateFulfillment)
}

// RegisterPublicRoutes 注册无需登录的 UUID 交付页接口。
func RegisterPublicRoutes(public gin.IRoutes, handler *PublicHandler) {
	if public == nil || handler == nil {
		panic("fulfillment public routes: required dependency is nil")
	}
	public.GET("/deliveries/:token", handler.GetDeliveryState)
	public.POST("/deliveries/:token/code/open", handler.OpenCode)
	public.GET("/deliveries/:token/code", handler.GetDeliveryState)
	public.POST("/deliveries/:token/code/close", handler.CloseCode)
	public.GET("/deliveries/:token/files", handler.DownloadFile)
}
