// Package exchangerate fetches published fiat reference rates.
package exchangerate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var currencyCodePattern = regexp.MustCompile(`^[A-Z]{3}$`)

// Rate is a published exchange-rate quote.
type Rate struct {
	Date  string  `json:"date"`
	Base  string  `json:"base"`
	Quote string  `json:"quote"`
	Rate  float64 `json:"rate"`
}

// Fetch gets one latest reference rate. Frankfurter publishes rates daily (or a
// few times per day); callers should not treat this as a live trading price.
func Fetch(ctx context.Context, base, quote string) (*Rate, error) {
	base = strings.ToUpper(strings.TrimSpace(base))
	quote = strings.ToUpper(strings.TrimSpace(quote))
	if !currencyCodePattern.MatchString(base) || !currencyCodePattern.MatchString(quote) {
		return nil, fmt.Errorf("invalid currency code: %s/%s", base, quote)
	}
	if base == quote {
		return &Rate{Date: time.Now().UTC().Format("2006-01-02"), Base: base, Quote: quote, Rate: 1}, nil
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet,
		fmt.Sprintf("https://api.frankfurter.dev/v2/rate/%s/%s", base, quote), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fetch exchange rate: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("exchange-rate provider returned HTTP %d", response.StatusCode)
	}

	var rate Rate
	if err := json.NewDecoder(response.Body).Decode(&rate); err != nil {
		return nil, fmt.Errorf("decode exchange rate: %w", err)
	}
	if rate.Base != base || rate.Quote != quote || rate.Rate <= 0 {
		return nil, fmt.Errorf("exchange-rate provider returned an invalid %s/%s quote", base, quote)
	}
	return &rate, nil
}
