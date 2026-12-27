import { existsSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import { categoryIcons, categoryIconPath } from './categoryIcons'

describe('built-in category icons', () => {
  it('has a searchable catalog without duplicate paths', () => {
    expect(categoryIcons.length).toBeGreaterThan(100)
    expect(new Set(categoryIcons.map(categoryIconPath)).size).toBe(categoryIcons.length)
  })

  it('ships every selected SVG with both storefront and admin assets', () => {
    for (const icon of categoryIcons) {
      const relative = categoryIconPath(icon).slice(1)
      expect(existsSync(resolve(process.cwd(), 'public', relative))).toBe(true)
      expect(existsSync(resolve(process.cwd(), '../user/public', relative))).toBe(true)
    }
  })
})
