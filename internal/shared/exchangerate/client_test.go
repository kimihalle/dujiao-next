package exchangerate

import (
	"context"
	"testing"
)

func TestFetchSameCurrency(t *testing.T) {
	quote, err := Fetch(context.Background(), "usd", "USD")
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if quote.Base != "USD" || quote.Quote != "USD" || quote.Rate != 1 {
		t.Fatalf("unexpected same-currency quote: %+v", quote)
	}
}

func TestFetchRejectsInvalidCurrency(t *testing.T) {
	if _, err := Fetch(context.Background(), "USDD", "CNY"); err == nil {
		t.Fatal("Fetch() should reject invalid currency codes")
	}
}
