export interface ExchangeRateQuote {
  base: string
  quote: string
  rate: number
  date: string
}

type RateResponse = {
  base?: unknown
  quote?: unknown
  rate?: unknown
  date?: unknown
}

const currencyCode = (value: string) => value.trim().toUpperCase()

/** Fetches the latest daily reference rate from Frankfurter's public API. */
export const fetchExchangeRate = async (
  baseCurrency: string,
  quoteCurrency: string,
  fetcher: typeof fetch = fetch,
): Promise<ExchangeRateQuote> => {
  const base = currencyCode(baseCurrency)
  const quote = currencyCode(quoteCurrency)
  if (!/^[A-Z]{3}$/.test(base) || !/^[A-Z]{3}$/.test(quote)) {
    throw new Error('Invalid currency code')
  }
  if (base === quote) return { base, quote, rate: 1, date: new Date().toISOString().slice(0, 10) }

  const controller = new AbortController()
  const timeout = setTimeout(() => controller.abort(), 10_000)
  try {
    const response = await fetcher(`https://api.frankfurter.dev/v2/rate/${base}/${quote}`, {
      headers: { Accept: 'application/json' },
      signal: controller.signal,
    })
    if (!response.ok) throw new Error(`Exchange-rate request failed (${response.status})`)

    const payload = await response.json() as RateResponse
    const rate = Number(payload.rate)
    const date = String(payload.date || '')
    if (!Number.isFinite(rate) || rate <= 0 || !/^\d{4}-\d{2}-\d{2}$/.test(date)) {
      throw new Error('Invalid exchange-rate response')
    }
    return { base, quote, rate, date }
  } finally {
    clearTimeout(timeout)
  }
}
