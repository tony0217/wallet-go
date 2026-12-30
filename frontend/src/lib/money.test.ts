import { describe, expect, it } from 'vitest'
import { formatChange, formatMoney, parseMoney } from './money'

describe('parseMoney', () => {
  it.each([
    ['150', 15000],
    ['150.5', 15050],
    ['0.29', 29],
    ['1,000.00', 100000],
    [' $1,000 ', 100000],
    ['0', 0],
    // 4.35 * 100 da 434.99999999999994: por eso no se multiplica.
    ['4.35', 435],
  ])('convierte %s en %d centavos', (text, cents) => {
    expect(parseMoney(text)).toBe(cents)
  })

  it.each(['', 'abc', '-5', '1.234', '1.2.3', '1e3', '1,00', '99999999999999999999'])('rechaza %j', (text) => {
    expect(parseMoney(text)).toBeNull()
  })
})

it('muestra los montos en pesos', () => {
  expect(formatMoney(100000)).toBe('$1,000.00')
  expect(formatChange(-30000)).toBe('-$300.00')
  expect(formatChange(30000)).toBe('+$300.00')
})
