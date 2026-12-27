import { describe, expect, it, vi } from 'vitest'
import { fetchExchangeRate } from './exchangeRate'

describe('fetchExchangeRate', () => {
  it('fetches and validates the latest rate for the requested currencies', async () => {
    const fetcher = vi.fn<typeof fetch>().mockResolvedValue(new Response(JSON.stringify({
      date: '2026-12-23', base: 'USD', quote: 'CNY', rate: 7.04,
    }), { status: 200, headers: { 'Content-Type': 'application/json' } }))

    await expect(fetchExchangeRate('usd', 'cny', fetcher)).resolves.toEqual({
      base: 'USD', quote: 'CNY', rate: 7.04, date: '2026-12-23',
    })
    expect(fetcher).toHaveBeenCalledWith('https://api.frankfurter.dev/v2/rate/USD/CNY', expect.any(Object))
  })

  it('returns 1 without a network request for identical currencies', async () => {
    const fetcher = vi.fn<typeof fetch>()
    await expect(fetchExchangeRate('USD', 'USD', fetcher)).resolves.toMatchObject({ rate: 1 })
    expect(fetcher).not.toHaveBeenCalled()
  })

  it('rejects invalid currency codes and invalid API responses', async () => {
    const fetcher = vi.fn<typeof fetch>().mockResolvedValue(new Response(JSON.stringify({ rate: 0 }), { status: 200 }))
    await expect(fetchExchangeRate('USDD', 'CNY', fetcher)).rejects.toThrow('Invalid currency code')
    await expect(fetchExchangeRate('USD', 'CNY', fetcher)).rejects.toThrow('Invalid exchange-rate response')
  })
})
