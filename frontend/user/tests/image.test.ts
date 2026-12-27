import test from 'node:test'
import assert from 'node:assert/strict'
import { getImageUrl } from '../src/utils/image.ts'

test('built-in category icon paths stay on the current storefront origin', () => {
  assert.equal(getImageUrl('/category-icons/social/telegram.svg'), '/category-icons/social/telegram.svg')
})

test('built-in banner preset paths stay on the current storefront origin', () => {
  assert.equal(getImageUrl('/banner-presets/social.webp'), '/banner-presets/social.webp')
})
