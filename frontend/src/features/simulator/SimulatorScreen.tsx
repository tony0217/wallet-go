import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { ErrorNotice } from '@/components/ErrorNotice'
import { Button } from '@/components/ui/button'
import { formatMoney } from '@/lib/money'
import { Person, type PersonState } from './Person'
import { BILL_CENTS, simulate } from './simulate'

const SCENES = [
  { people: 20, bills: 5, personWidth: 'max(44px, 8.5%)' },
  { people: 100, bills: 10, personWidth: 'max(23px, 4.1%)' },
] as const

const REPLAY_MS = 450

function prefersReducedMotion(): boolean {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

export function SimulatorScreen() {
  const client = useQueryClient()
  const [scene, setScene] = useState<(typeof SCENES)[number]>(SCENES[0])
  // Cuántas entregas ya se mostraron. Las peticiones reales terminan antes de empezar a mostrarlas.
  const [shown, setShown] = useState(0)
  const simulation = useMutation({
    mutationFn: () => simulate(scene.people, scene.bills),
    onSuccess: (result) => setShown(prefersReducedMotion() ? result.servedOrder.length : 0),
    onSettled: () => {
      void client.invalidateQueries()
    },
  })

  const result = simulation.data
  const servedCount = result?.servedOrder.length ?? 0
  const isReplaying = result !== undefined && shown < servedCount
  const isDone = result !== undefined && !isReplaying
  const isBusy = simulation.isPending || isReplaying

  useEffect(() => {
    if (!isReplaying) return
    const timer = setTimeout(() => setShown(shown + 1), REPLAY_MS)
    return () => clearTimeout(timer)
  }, [isReplaying, shown])

  const served = new Set(result?.servedOrder.slice(0, shown))
  const billsLeft = scene.bills - shown
  const boxCents = isDone ? result.finalBalanceCents : billsLeft * BILL_CENTS

  function stateOf(person: number): PersonState {
    if (served.has(person)) return 'served'
    if (!isDone) return 'waiting'
    return result.failed > 0 ? 'unattended' : 'refused'
  }

  function sentence(): string {
    if (simulation.isPending) return `Las ${scene.people} piden al mismo tiempo…`
    if (isReplaying) return 'La caja atendió a una persona a la vez…'
    if (!isDone) {
      return `Hay ${formatMoney(scene.bills * BILL_CENTS)} en la caja y ${scene.people} personas quieren ${formatMoney(BILL_CENTS)} cada una. No alcanza para todas.`
    }
    if (result.failed > 0) {
      return `${servedCount} personas recibieron ${formatMoney(BILL_CENTS)}, ${result.refused} no porque la caja se vació y ${result.failed} no tuvieron respuesta por un error técnico.`
    }
    return `${servedCount} personas recibieron ${formatMoney(BILL_CENTS)}. Las otras ${result.refused} no, porque la caja se vació.`
  }

  return (
    <>
      <h1 className="text-[26px] leading-tight font-bold">¿Qué pasa si todos piden dinero a la vez?</h1>
      <p className="mt-1.5 mb-5 max-w-[62ch]">
        La caja es una cuenta. Cada persona es una transferencia real de {formatMoney(BILL_CENTS)} que sale de esa cuenta.
      </p>
      <div className="mb-5 flex flex-wrap gap-3">
        <div role="group" aria-label="Cuántas personas piden" className="flex flex-wrap gap-2">
          {SCENES.map((option) => (
            <Button
              key={option.people}
              variant="choice"
              aria-pressed={option === scene}
              disabled={isBusy}
              onClick={() => {
                setScene(option)
                setShown(0)
                simulation.reset()
              }}
            >
              {option.people} personas
            </Button>
          ))}
        </div>
        <Button
          disabled={isBusy}
          onClick={() => {
            setShown(0)
            simulation.mutate()
          }}
        >
          {isBusy ? 'Entregando…' : isDone ? 'Repetir' : 'Que pidan todos a la vez'}
        </Button>
      </div>

      {simulation.isError && (
        <div className="mb-5">
          <ErrorNotice error={simulation.error} hint="La simulación no terminó. Puedes lanzarla otra vez." />
        </div>
      )}

      <section className="rounded-[10px] bg-card px-[clamp(16px,4vw,36px)] py-7">
        <p aria-live="polite" className="mb-6 text-2xl leading-tight font-semibold">
          {sentence()}
        </p>
        <div className="grid gap-8 md:grid-cols-[260px_minmax(0,1fr)]">
          <div>
            <h2 className="mb-2.5 font-semibold">La caja</h2>
            <div className="rounded-lg border-3 border-t-14 border-foreground p-4">
              <p className="mb-3 text-[34px] leading-tight font-semibold font-stretch-[112%]">{formatMoney(boxCents)}</p>
              <div aria-hidden="true" className="grid grid-cols-2 gap-2">
                {Array.from({ length: scene.bills }, (_, bill) =>
                  bill < billsLeft ? (
                    <div key={bill} className="grid h-10 place-items-center rounded bg-success font-semibold text-white">
                      $100
                    </div>
                  ) : (
                    <div key={bill} className="grid h-10 place-items-center rounded border-2 border-dashed border-input text-muted-foreground">
                      Entregado
                    </div>
                  ),
                )}
              </div>
            </div>
          </div>
          <div>
            <h2 className="mb-2.5 font-semibold">Las {scene.people} personas</h2>
            <div className="grid gap-2" style={{ gridTemplateColumns: `repeat(auto-fill, minmax(${scene.personWidth}, 1fr))` }}>
              {Array.from({ length: scene.people }, (_, person) => (
                <Person key={person} state={stateOf(person)} />
              ))}
            </div>
            <p className="mt-4.5 flex flex-wrap items-baseline gap-x-7 gap-y-2">
              {(simulation.isPending || result) && <Tally count={shown} label="con dinero" className="text-success" />}
              {isDone ? (
                <>
                  <Tally count={result.refused} label="sin dinero" className="text-warning" />
                  <Tally count={result.failed} label="errores técnicos" className={result.failed > 0 ? 'text-destructive' : 'text-muted-foreground'} />
                </>
              ) : (
                <Tally count={scene.people - shown} label="esperando" className="text-primary" />
              )}
            </p>
          </div>
        </div>

        {isDone && (
          <div className="mt-7 grid gap-3.5 md:grid-cols-2">
            <div className="rounded-md bg-success-soft px-4.5 py-4 text-success">
              <strong>Con esta billetera</strong>
              <p className="mt-1">Atiende a una persona a la vez. Cuando la caja queda vacía, dice que no.</p>
            </div>
            <div className="rounded-md bg-destructive-soft px-4.5 py-4 text-destructive">
              <strong>Sin protección</strong>
              <p className="mt-1">Varias personas verían el mismo billete y todas se lo llevarían. Se entregaría dinero que no existe.</p>
            </div>
          </div>
        )}
      </section>
    </>
  )
}

function Tally({ count, label, className }: { count: number; label: string; className: string }) {
  return (
    <span className={className}>
      <strong className="text-2xl">{count}</strong> {label}
    </span>
  )
}
