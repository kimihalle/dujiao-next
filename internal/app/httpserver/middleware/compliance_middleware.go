package middleware

import (
	complianceapp "github.com/dujiao-next/internal/modules/compliance/application"
	"github.com/gin-gonic/gin"
)

// PaymentComplianceRequired is kept as a no-op compatibility hook. Admin payment
// routes no longer install a compliance acknowledgement gate.
func PaymentComplianceRequired(_ *complianceapp.Service) gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() }
}
