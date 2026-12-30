import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, expect, it, vi } from 'vitest'
import { apiError, json, renderWithApi, stubApi } from '@/test/fakeApi'
import { SimulatorScreen } from './SimulatorScreen'

beforeEach(() => vi.stubGlobal('matchMedia', () => ({ matches: true })))

const people = (container: HTMLElement, state: string) => container.querySelectorAll(`[data-state=${state}]`).length

it('muestra quién recibió dinero, quién no y el saldo que devolvió la API', async () => {
  const served: string[] = []
  stubApi((call) => {
    if (call.path === '/v1/transfers') {
      if (served.length === 5) return apiError(409, 'INSUFFICIENT_FUNDS', 'Saldo insuficiente')
      served.push(`t${served.length}`)
      return json(201, { id: served.at(-1) })
    }
    if (call.path.includes('/movements')) return json(200, { movements: served.map((id) => ({ transfer_id: id })), next_cursor: null })
    return json(200, { id: 'box', balance_cents: 0 })
  })
  const { container } = renderWithApi(<SimulatorScreen />)
  expect(people(container, 'waiting')).toBe(20)

  await userEvent.click(screen.getByRole('button', { name: 'Que pidan todos a la vez' }))

  expect(await screen.findByText('5 personas recibieron $100.00. Las otras 15 no, porque la caja se vació.')).toBeInTheDocument()
  expect([people(container, 'served'), people(container, 'refused')]).toEqual([5, 15])
  expect(screen.getByText('$0.00')).toBeInTheDocument()
})

it('no presenta un error técnico como un rechazo', async () => {
  stubApi(() => apiError(500, 'INTERNAL_ERROR', 'Ocurrió un error inesperado'))
  renderWithApi(<SimulatorScreen />)

  await userEvent.click(screen.getByRole('button', { name: 'Que pidan todos a la vez' }))

  expect(await screen.findByRole('alert')).toHaveTextContent('La simulación no terminó')
})
