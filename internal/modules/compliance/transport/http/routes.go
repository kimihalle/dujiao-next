package compliancehttp

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes is retained for module compatibility but intentionally registers no routes.
// The application no longer exposes compliance acknowledgement endpoints.
func RegisterAdminRoutes(_ *gin.RouterGroup, _ *AdminHandler) {}
