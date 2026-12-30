import { AccountsScreen } from '@/features/accounts/AccountsScreen'
import { ActivityScreen } from '@/features/activity/ActivityScreen'
import { SimulatorScreen } from '@/features/simulator/SimulatorScreen'
import { TransferScreen } from '@/features/transfers/TransferScreen'
import { SCREENS, useRoute } from '@/lib/route'

export function App() {
  const { screen, param } = useRoute()
  return (
    <>
      <header className="border-b border-border bg-card">
        <div className="mx-auto flex max-w-[1120px] flex-wrap items-center justify-between gap-x-8 px-5">
          <strong className="py-3.5 text-xl font-stretch-[118%]">Billetera</strong>
          <nav aria-label="Principal" className="flex flex-wrap gap-x-4 sm:gap-x-5.5">
            {Object.entries(SCREENS).map(([name, label]) => (
              <a
                key={name}
                href={`#/${name}`}
                aria-current={name === screen ? 'page' : undefined}
                className="flex min-h-13 items-center border-b-3 border-transparent aria-[current=page]:border-primary aria-[current=page]:font-semibold aria-[current=page]:text-primary"
              >
                {label}
              </a>
            ))}
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-[1120px] px-5 pt-8 pb-12">
        {screen === 'cuentas' && <AccountsScreen />}
        {screen === 'transferir' && <TransferScreen key={param} sourceId={param} />}
        {screen === 'actividad' && <ActivityScreen />}
        {screen === 'simulador' && <SimulatorScreen />}
      </main>
      <footer className="mx-auto max-w-[1120px] px-5 pb-8 text-sm text-muted-foreground">
        Demo con datos ficticios. No hay inicio de sesión: cualquiera puede ver estas cuentas.
      </footer>
    </>
  )
}
