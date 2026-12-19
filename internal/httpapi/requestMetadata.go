package httpapi

import (
	"github.com/Prem-Tomar/payment-api/internal/application"
	"github.com/Prem-Tomar/payment-api/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func buildRequestMetadata(c *gin.Context) application.RequestMetadata {
	requestID, _ := c.Get("request_id")
	requestIDValue, _ := requestID.(string)

	merchantID, _ := c.Get(middlewares.MerchantIDKey)
	merchantIDValue, _ := merchantID.(string)

	return application.RequestMetadata{
		RequestID:      requestIDValue,
		IdempotencyKey: c.GetHeader("Idempotency-Key"),
		MerchantID:     merchantIDValue,
	}
}
