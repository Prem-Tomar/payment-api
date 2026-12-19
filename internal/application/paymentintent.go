package application

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("Payment creation intent is not implemented")
var ErrInvalidRequestMetadata = errors.New("required request metadata is missing")
var ErrMerchantScopeRequired = errors.New(
	"merchant identity is required",
)

// type RequestMetadata struct {
// 	RequestID      string
// 	IdempotencyKey string
// 	MerchantID     string
// }

type CreatePaymentIntentInput struct {
	MerchantRef string
	CustomerRef string
	Amount      int
	Currency    string
	Metadata    RequestMetadata
}

type CreatePaymentIntentResult struct {
	ID      string
	Status  PaymentIntentState
	Message string
}

type CreatePaymentIntentUseCase interface {
	CreatePaymentIntent(ctx context.Context, input CreatePaymentIntentInput) (CreatePaymentIntentResult, error)
}

type PaymentIntentService struct {
}

func (PaymentIntentService) CreatePaymentIntent(ctx context.Context, input CreatePaymentIntentInput) (CreatePaymentIntentResult, error) {

	if err := ctx.Err(); err != nil {
		return CreatePaymentIntentResult{}, err
	}
	_ = input

	return CreatePaymentIntentResult{
		ID:      "pi_placeholder_001",
		Status:  PaymentIntentStateCreated,
		Message: "Payment intent creation is not implemented.",
	}, nil
}

// service class
type FakePaymentIntentService struct {
	idGenerator PaymentIntentIDGenerator
}

// constructor
func NewFakePaymentIntentService(idGenerator PaymentIntentIDGenerator) FakePaymentIntentService {
	return FakePaymentIntentService{
		idGenerator: idGenerator,
	}
}

func (s FakePaymentIntentService) CreatePaymentIntent(ctx context.Context, input CreatePaymentIntentInput) (CreatePaymentIntentResult, error) {
	if err := ctx.Err(); err != nil {
		return CreatePaymentIntentResult{}, err
	}

	if input.Metadata.RequestID == "" ||
		input.Metadata.IdempotencyKey == "" ||
		input.Metadata.MerchantID == "" {
		return CreatePaymentIntentResult{}, ErrInvalidRequestMetadata
	}

	if s.idGenerator == nil {
		return CreatePaymentIntentResult{}, errors.New("payment intent ID generator is required")
	}

	return CreatePaymentIntentResult{
		ID:      s.idGenerator.NewID(),
		Status:  PaymentIntentStateCreated,
		Message: "Fake payment intent result.",
	}, nil
}
