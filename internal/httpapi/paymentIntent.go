package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Prem-Tomar/payment-api/internal/application"
	"github.com/Prem-Tomar/payment-api/internal/httpapi/dto"
	"github.com/Prem-Tomar/payment-api/internal/httpapi/utility"
	"github.com/gin-gonic/gin"
)

func createPaymentIntentHandler(useCase application.CreatePaymentIntentUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request dto.CreatePaymentIntentRequest

		if err := c.ShouldBindJSON(&request); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				writeError(
					c,
					http.StatusRequestEntityTooLarge,
					ErrRequestTooLarge,
					"Request body to large",
				)
				return
			}

			if code, message, ok := mapValidationError(err); ok {
				writeError(c, http.StatusBadRequest, code, message)
				return
			}

			writeError(
				c,
				http.StatusBadRequest,
				ErrInvalidRequest,
				"invalid request body",
			)
			return

		}

		currency, valid := normalizeCurrency(request.Currency)
		if !valid {
			writeError(
				c,
				http.StatusBadRequest,
				ErrInvalidCurrency,
				"currency must contain exactly 3 English letters",
			)
			return
		}

		merchantRef, valid := normalizeReference(request.MerchantRef, true)

		if !valid {
			writeError(
				c,
				http.StatusBadRequest,
				ErrInvalidReference,
				"Marchant reference is required",
			)
			return
		}
		customerRef, _ := normalizeReference(request.CustomerRef, false)

		metadata := buildRequestMetadata(c)
		if metadata.IdempotencyKey == "" || metadata.MerchantID == "" || metadata.RequestID == "" {
			writeError(c, http.StatusBadRequest, ErrValidation, "required request metadata is missing")
			return
		}

		input := application.CreatePaymentIntentInput{
			MerchantRef: merchantRef,
			CustomerRef: customerRef,
			Amount:      int(request.Amount),
			Currency:    currency,
			Metadata:    metadata,
		}
		result, err := useCase.CreatePaymentIntent(c.Request.Context(), input)

		if errors.Is(err, context.Canceled) {
			writeError(
				c,
				499,
				ErrRequestCanceled,
				"request was canceled",
			)
			return
		}

		if errors.Is(err, context.DeadlineExceeded) {
			writeError(
				c,
				http.StatusGatewayTimeout,
				ErrGatewayTimeout,
				"request deadline exceeded",
			)

			return
		}
		if errors.Is(err, application.ErrNotImplemented) {
			writeError(
				c,
				http.StatusNotImplemented,
				ErrNotImplemented,
				"payment intent creation is not implemented",
			)
			return
		}

		if err != nil {
			writeError(
				c,
				http.StatusInternalServerError,
				ErrInternal,
				"internal server error",
			)
			return
		}
		// response := dto.CreatePaymentIntentResponse{
		// 	Status: string(result.Status),
		// 	ID:     result.ID,
		// }
		response := utility.CreatePaymentIntentResponseHelper(result)
		c.JSON(http.StatusCreated, response)

	}
}

func getPaymentIntentHandler(useCase application.GetPaymentIntentUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := strings.TrimSpace(c.Param("id"))

		if id == "" {
			writeError(
				c,
				http.StatusBadRequest,
				ErrValidation,
				"payment intent id is required",
			)
			return
		}

		metadata := buildRequestMetadata(c)

		result, err := useCase.GetPaymentIntent(
			c.Request.Context(),
			application.GetPaymentIntentInput{
				ID:         id,
				MerchantID: metadata.MerchantID,
			},
		)

		if errors.Is(err, application.ErrInvalidRequestMetadata) {
			writeError(
				c,
				http.StatusBadRequest,
				ErrValidation,
				"required request metadata is missing",
			)
			return
		}
		if errors.Is(err, application.ErrMerchantScopeRequired) {
			writeError(c, http.StatusBadRequest, ErrInvalidReference, "merchant Identity is required")
			return
		}
		if errors.Is(err, application.ErrPaymentIntentNotFound) {
			writeError(
				c,
				http.StatusNotFound,
				ErrorNotFound,
				"payment intent not found",
			)
			return
		}

		if err != nil {
			writeError(
				c,
				http.StatusInternalServerError,
				ErrInternal,
				"unable to retrieve payment intent",
			)
			return
		}

		c.JSON(http.StatusOK, dto.GetPaymentIntentResponse{
			ID: result.ID,
		})
	}
}

func confirmPaymentIntentHandler(c *gin.Context) {

	id := strings.TrimSpace(c.Param("id"))

	if id == "" {
		writeError(
			c,
			http.StatusBadRequest,
			ErrValidation,
			"payment intent id is required",
		)
		return
	}

	writeError(
		c,
		http.StatusNotImplemented,
		ErrNotImplemented,
		"payment intent confirmation is not implemented",
	)
}
