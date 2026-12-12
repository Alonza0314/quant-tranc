import { useState } from 'react'
import Modal from '../modal/modal'
import { api, extractErrorMessage } from '../../apiClient'
import type { Holding, StrategyInfo } from '../../api'
import { STOCK_CODE_PATTERN } from '../stockSearch/StockSearch'
import { money, taipeiToday } from '../../format'
import styles from './holding-modal.module.css'

export interface HoldingDraft {
  code: string
  name?: string
  strategyId: string
  entryPrice?: number
  shares?: number
}

interface HoldingModalProps {
  draft: HoldingDraft | null // null: closed
  strategies: StrategyInfo[]
  onClose: () => void
  onSaved: (holding: Holding) => void
}

// HoldingModal records a stock the user bought in their broker's app, so
// the app can tell them when its strategy says sell.
export default function HoldingModal({ draft, strategies, onClose, onSaved }: HoldingModalProps) {
  if (!draft) return null
  // keyed so each opening starts from its own draft
  return <HoldingForm key={`${draft.code}-${draft.strategyId}`} draft={draft} strategies={strategies} onClose={onClose} onSaved={onSaved} />
}

function HoldingForm({ draft, strategies, onClose, onSaved }: HoldingModalProps & { draft: HoldingDraft }) {
  const [code, setCode] = useState(draft.code)
  const [strategyId, setStrategyId] = useState(draft.strategyId || strategies[0]?.id || '')
  const [entryDate, setEntryDate] = useState(taipeiToday())
  const [entryPrice, setEntryPrice] = useState(draft.entryPrice ? String(draft.entryPrice) : '')
  const [shares, setShares] = useState(draft.shares ? String(draft.shares) : '')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  const priceValue = Number(entryPrice)
  const sharesValue = Number(shares)
  const valid = STOCK_CODE_PATTERN.test(code) && strategyId !== '' && entryDate !== '' &&
    priceValue > 0 && Number.isInteger(sharesValue) && sharesValue > 0

  async function submit() {
    if (!valid) return
    setSaving(true)
    setError('')
    try {
      const r = await api.addHolding({ code, strategyId, entryDate, entryPrice: priceValue, shares: sharesValue })
      onSaved(r.data)
    } catch (e) {
      setError(extractErrorMessage(e, '儲存失敗'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      isOpen
      onClose={onClose}
      title={draft.name ? `記錄買進：${draft.code} ${draft.name}` : '記錄買進'}
      onSubmit={submit}
      submitLabel={saving ? '儲存中…' : '儲存'}
      submitDisabled={!valid || saving}
    >
      <p className={styles.hint}>
        在券商 App 成交後，把實際的成交價和股數記下來。之後每天收盤後，會依這筆持股所屬策略的規則判斷要不要賣。
      </p>
      <div className={styles.form}>
        <label>
          股票代號
          <input value={code} onChange={(e) => setCode(e.target.value.trim().toUpperCase())} inputMode="text" maxLength={6} disabled={!!draft.code} />
        </label>
        <label>
          依照的策略
          <select value={strategyId} onChange={(e) => setStrategyId(e.target.value)}>
            {strategies.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
          </select>
        </label>
        <label>
          成交日期
          <input type="date" value={entryDate} max={taipeiToday()} onChange={(e) => setEntryDate(e.target.value)} />
        </label>
        <label>
          成交價
          <input type="number" min="0" step="0.01" value={entryPrice} onChange={(e) => setEntryPrice(e.target.value)} />
        </label>
        <label>
          股數
          <input type="number" min="1" step="1" value={shares} onChange={(e) => setShares(e.target.value)} />
          <span className={styles.unit}>1 張 = 1,000 股</span>
        </label>
        <div className={styles.total}>
          成交金額約 <b>{valid ? money(priceValue * sharesValue) : '—'}</b>（未含手續費）
        </div>
      </div>
      {error && <p className={styles.error} role="alert">{error}</p>}
    </Modal>
  )
}
