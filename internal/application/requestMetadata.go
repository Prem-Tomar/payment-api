
package application

type RequestMetadata struct {
	RequestID      string
	IdempotencyKey string
	MerchantID     string
}
