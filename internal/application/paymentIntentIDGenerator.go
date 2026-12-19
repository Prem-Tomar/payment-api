package application

type PaymentIntentIDGenerator interface {
	NewID() string
}
