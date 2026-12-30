export type PersonState = 'waiting' | 'served' | 'refused' | 'unattended'

const BODY: Record<PersonState, string> = {
  waiting: 'fill-[#5c6fc4]',
  served: 'fill-success',
  refused: 'fill-[#c3c9d6]',
  unattended: 'fill-[#c3c9d6]',
}

export function Person({ state }: { state: PersonState }) {
  return (
    <svg viewBox="0 0 48 62" data-state={state} aria-hidden="true" className="block h-auto w-full">
      <g className={BODY[state]}>
        <circle cx="24" cy="13" r="10" />
        <path d="M5 46 C5 33 13 27 24 27 C35 27 43 33 43 46 Z" />
      </g>
      {state === 'served' && (
        <g strokeWidth="2">
          <rect x="6" y="39" width="36" height="20" rx="3" className="fill-success stroke-white" />
          <text x="24" y="54" textAnchor="middle" fontSize="14" fontWeight="700" className="fill-white stroke-none">
            $100
          </text>
        </g>
      )}
      {state === 'refused' && (
        <g className="stroke-white">
          <circle cx="24" cy="49" r="10" strokeWidth="2" className="fill-warning" />
          <path d="M20 45 L28 53 M28 45 L20 53" strokeWidth="3" strokeLinecap="round" />
        </g>
      )}
    </svg>
  )
}
