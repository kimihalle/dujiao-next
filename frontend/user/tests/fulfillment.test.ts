import assert from 'node:assert/strict'
import test from 'node:test'
import { absolutizeDeliveryLine } from '../src/utils/fulfillment.ts'

test('absolutizes relative 2FA delivery links with the current storefront origin', () => {
  assert.equal(
    absolutizeDeliveryLine('+999001190000----/2fa/abc123', 'https://shop.example.com/'),
    '+999001190000----https://shop.example.com/2fa/abc123',
  )
})

test('keeps absolute delivery links and non-link delivery lines unchanged', () => {
  assert.equal(
    absolutizeDeliveryLine('+999001190000----https://delivery.example.com/2fa/abc123', 'https://shop.example.com'),
    '+999001190000----https://delivery.example.com/2fa/abc123',
  )
  assert.equal(absolutizeDeliveryLine('username----password', 'https://shop.example.com'), 'username----password')
})
