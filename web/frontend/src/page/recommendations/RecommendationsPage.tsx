import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import PageLayout from '../../components/pageLayout/PageLayout'
import Section from '../../components/section/Section'
import Button from '../../components/button/button'
import HistoryStatus from '../../components/historyStatus/HistoryStatus'
import HoldingModal, { type HoldingDraft } from '../../components/holdingModal/HoldingModal'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { useStrategies } from '../../hooks/useStrategies'
import { api, extractErrorMessage } from '../../apiClient'
import type { BuyRecommendation, HoldingRecommendation, RecommendationsResponse } from '../../api'
import { money, price, shares, signedPct, toneOf } from '../../format'
import styles from './recommendations-page.module.css'

function BuyCard({ buy, onBought }: { buy: BuyRecommendation, onBought: () => void }) {
  return (
    <article className={`${styles.card} ${buy.backup ? styles.backup : ''}`}>
      <div className={styles.cardHead}>
        <Link to={`/recommendations/${buy.strategyId}/${buy.code}`} className={styles.stock}>
          <b>{buy.code}</b> {buy.name}
          <span className={styles.market}>{buy.market === 'otc' ? '上櫃' : '上市'}</span>
        </Link>
        <span className={styles.rank}>#{buy.rank}</span>
      </div>
      <p className={styles.reason}>{buy.reason}</p>
      <span className={styles.more} aria-hidden="true">看詳情 →</span>
      <ul className={styles.chips}>
        {buy.metrics.map((m) => <li key={m.label}><span>{m.label}</span> {m.value}</li>)}
      </ul>
      <div className={styles.order}>
        <div>
          <span className={styles.label}>收盤價</span>
          <b>{price(buy.close)}</b>
        </div>
        <div>
          <span className={styles.label}>建議買進</span>
          <b>{buy.shares > 0 ? shares(buy.shares) : '—'}</b>
        </div>
        <div>
          <span className={styles.label}>約需</span>
          <b>{buy.shares > 0 ? money(buy.amount) : '—'}</b>
        </div>
        {!buy.backup && buy.shares > 0 && (
          <span className={styles.above}>
            <Button variant="secondary" onClick={onBought}>已買進，記錄</Button>
          </span>
        )}
      </div>
    </article>
  )
}

function HoldingRow({ h, onSold }: { h: HoldingRecommendation, onSold?: () => void }) {
  return (
    <tr>
      <td>
        <Link to={`/recommendations/${h.strategyId}/${h.code}`} className={styles.stockCell}><b>{h.code}</b> {h.name}</Link>
        <div className={styles.sub}>{h.strategyName}</div>
      </td>
      <td className={styles.num}>
        {price(h.close)}
        <div className={styles.sub}>成本 {price(h.entryPrice)}</div>
      </td>
      <td className={`${styles.num} ${styles[toneOf(h.return) ?? 'flat']}`}>{signedPct(h.return)}</td>
      <td className={styles.num}>{shares(h.shares)}</td>
      <td className={styles.reasonCell}>
        {h.reason}
        {(h.stopPrice != null || h.takeProfitPrice != null) && (
          <div className={styles.sub}>
            {h.stopPrice != null && <>停損 {price(h.stopPrice)}</>}
            {h.stopPrice != null && h.takeProfitPrice != null && '・'}
            {h.takeProfitPrice != null && <>停利 {price(h.takeProfitPrice)}</>}
          </div>
        )}
      </td>
      {onSold && (
        <td className={styles.num}>
          <Button variant="secondary" onClick={onSold}>已賣出</Button>
        </td>
      )}
    </tr>
  )
}

function HoldingTable({ rows, onSold }: { rows: HoldingRecommendation[], onSold?: (h: HoldingRecommendation) => void }) {
  return (
    <div className={styles.tableWrap}>
      <table className={styles.table}>
        <thead>
          <tr>
            <th>股票 / 策略</th>
            <th className={styles.num}>收盤</th>
            <th className={styles.num}>報酬</th>
            <th className={styles.num}>股數</th>
            <th>判斷</th>
            {onSold && <th aria-label="操作" />}
          </tr>
        </thead>
        <tbody>
          {rows.map((h) => <HoldingRow key={h.holdingId} h={h} onSold={onSold && (() => onSold(h))} />)}
        </tbody>
      </table>
    </div>
  )
}

export default function RecommendationsPage() {
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()
  const strategies = useStrategies(useCallback((e: unknown) => addError(extractErrorMessage(e, '無法取得策略庫')), [addError]))
  const [data, setData] = useState<RecommendationsResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [draft, setDraft] = useState<HoldingDraft | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      setData((await api.getRecommendations()).data)
    } catch (e) {
      addError(extractErrorMessage(e, '無法取得推薦清單'))
    } finally {
      setLoading(false)
    }
  }, [addError])

  useEffect(() => {
    load()
  }, [load])

  async function sold(h: HoldingRecommendation) {
    if (!window.confirm(`確定已在券商賣出 ${h.code} ${h.name}？這筆持股會從清單移除。`)) return
    try {
      await api.deleteHolding(h.holdingId)
      addSuccess(`已移除 ${h.code} ${h.name}`)
      load()
    } catch (e) {
      addError(extractErrorMessage(e, '移除失敗'))
    }
  }

  const rec = data?.recommendations
  const sells = rec?.holdings.filter((h) => h.action === 'sell') ?? []
  const holds = rec?.holdings.filter((h) => h.action === 'hold') ?? []
  const noPlans = data && data.settings.plans.length === 0

  return (
    <PageLayout
      title="今日推薦"
      subtitle={rec?.date
        ? <>依 <b>{rec.date}</b> 收盤資料掃描全市場，請在<b>下一個交易日開盤</b>時用券商 App 下單。這些是照規則算出的結果，不是投資建議。</>
        : '每天收盤後掃描全市場，依你套用的策略列出要買和要賣的股票。'}
      actions={<Button variant="secondary" onClick={load} disabled={loading}>{loading ? '更新中…' : '重新整理'}</Button>}
    >
      <HistoryStatus needDays={250} onReady={load} />

      {noPlans && (
        <div className={styles.empty}>
          <h3>還沒有套用策略</h3>
          <p>到<Link to="/strategies">策略與模擬</Link>挑一個策略，模擬過覺得可以，再按「套用到每日推薦」。</p>
        </div>
      )}

      {sells.length > 0 && (
        <Section title={`要賣出（${sells.length}）`} description="這些持股觸發了所屬策略的出場條件。賣出後按「已賣出」從持股移除。">
          <HoldingTable rows={sells} onSold={sold} />
        </Section>
      )}

      {rec && data && data.settings.plans.length > 0 && (
        <Section title="要買進" description={`總資金 ${money(data.settings.capital)}，每個策略依分配比例與持有檔數算出每檔預算；收盤價只是參考，開盤價可能不同。`}>
          {rec.plans.map((plan) => {
            const buys = rec.buys.filter((b) => b.strategyId === plan.strategyId)
            const main = buys.filter((b) => !b.backup)
            const backups = buys.filter((b) => b.backup)
            return (
              <div key={plan.strategyId} className={styles.plan}>
                <div className={styles.planHead}>
                  <h4><Link to={`/strategies/${plan.strategyId}`}>{plan.strategyName}</Link></h4>
                  <span className={styles.planMeta}>
                    預算 {money(plan.budget)}・已持有 {plan.held} / {plan.maxPositions} 檔・今天符合條件 {plan.matches} 檔
                  </span>
                </div>
                {plan.note && <p className={styles.planNote}>{plan.note}</p>}
                {main.length > 0 && (
                  <div className={styles.cards}>
                    {main.map((b) => (
                      <BuyCard
                        key={b.code}
                        buy={b}
                        onBought={() => setDraft({ code: b.code, name: b.name, strategyId: b.strategyId, entryPrice: b.close, shares: b.shares })}
                      />
                    ))}
                  </div>
                )}
                {backups.length > 0 && (
                  <details className={styles.backups}>
                    <summary>備選 {backups.length} 檔（空位已滿，或排名較後）</summary>
                    <div className={styles.cards}>
                      {backups.map((b) => <BuyCard key={b.code} buy={b} onBought={() => undefined} />)}
                    </div>
                  </details>
                )}
              </div>
            )
          })}
        </Section>
      )}

      {holds.length > 0 && (
        <Section title={`續抱（${holds.length}）`} description="出場條件還沒觸發，不用動作。">
          <HoldingTable rows={holds} />
        </Section>
      )}

      <HoldingModal
        draft={draft}
        strategies={strategies}
        onClose={() => setDraft(null)}
        onSaved={(h) => {
          setDraft(null)
          addSuccess(`已記錄 ${h.code} ${h.name}`)
          load()
        }}
      />
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
    </PageLayout>
  )
}
