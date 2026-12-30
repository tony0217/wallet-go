export interface Account {
  id: string
  name: string
  balance_cents: number
  created_at: string
}

export interface Movement {
  id: number
  type: 'initial_deposit' | 'transfer_debit' | 'transfer_credit'
  amount_cents: number
  transfer_id: string | null
  counterparty_account_id: string | null
  created_at: string
}

export interface MovementPage {
  movements: Movement[]
  next_cursor: number | null
}

export interface TransferData {
  source_account_id: string
  destination_account_id: string
  amount_cents: number
}

export interface Transfer extends TransferData {
  id: string
  created_at: string
}

export type AuditResult = 'success' | 'rejected' | 'error'

export interface AuditEvent {
  id: number
  created_at: string
  request_id: string
  action: 'account.create' | 'transfer.create'
  resource_id: string | null
  result: AuditResult
  error_code: string | null
  metadata: {
    initial_balance_cents?: number
    source_account_id?: string
    destination_account_id?: string
    amount_cents?: number
    idempotent_replay?: boolean
  }
}

export interface AuditPage {
  audit_events: AuditEvent[]
  next_cursor: number | null
}
