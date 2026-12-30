import { useSyncExternalStore } from 'react'

// Cuatro pantallas no justifican una librería de rutas. El hash funciona en cualquier
// servidor de archivos y conserva el botón "atrás" del navegador.
export const SCREENS = { cuentas: 'Cuentas', transferir: 'Transferir', actividad: 'Actividad', simulador: 'Simulador' } as const

export type Screen = keyof typeof SCREENS

function subscribe(onChange: () => void) {
  window.addEventListener('hashchange', onChange)
  return () => window.removeEventListener('hashchange', onChange)
}

export function useRoute(): { screen: Screen; param?: string } {
  const hash = useSyncExternalStore(subscribe, () => window.location.hash)
  const [name = '', param] = hash.replace(/^#\/?/, '').split('/')
  return { screen: Object.hasOwn(SCREENS, name) ? (name as Screen) : 'cuentas', param }
}

export function transferPath(sourceId: string): string {
  return `#/transferir/${sourceId}`
}
