package application

import (
	"fmt"
	"sync/atomic"
)

type FakePaymentIntentIDGenerator struct {
	counter atomic.Uint64
}

func (g *FakePaymentIntentIDGenerator) NewID() string {
	id := g.counter.Add(1)

	return fmt.Sprintf("fake-payment-intent-%d", id)
}
