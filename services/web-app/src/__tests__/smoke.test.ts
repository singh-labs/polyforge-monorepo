import { describe, expect, it } from 'vitest'

describe('smoke', () => {
  it('adds numbers', () => {
    const sum = 2 + 3
    expect(sum).toBe(5)
  })
})
