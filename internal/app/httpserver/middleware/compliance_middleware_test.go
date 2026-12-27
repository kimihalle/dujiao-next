package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestLegacyPaymentComplianceMiddlewareDoesNotBlock(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	reached := false
	r.Use(PaymentComplianceRequired(nil))
	r.GET("/payment", func(c *gin.Context) {
		reached = true
		response.Success(c, gin.H{"reached": true})
	})

	recorder := httptest.NewRecorder()
	r.ServeHTTP(recorder, httptest.NewRequest("GET", "/payment", nil))

	require.True(t, reached)
	require.Equal(t, 200, recorder.Code)
	require.Contains(t, recorder.Body.String(), `"reached":true`)
}
