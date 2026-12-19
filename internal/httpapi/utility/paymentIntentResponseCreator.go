package utility

import (
	"github.com/Prem-Tomar/payment-api/internal/application"
	"github.com/Prem-Tomar/payment-api/internal/httpapi/dto"
)

func CreatePaymentIntentResponseHelper(result application.CreatePaymentIntentResult) dto.CreatePaymentIntentResponse {
	return dto.CreatePaymentIntentResponse{
		Status: string(result.Status),
		ID:     result.ID,
	}
}

// SEQ  4 Done