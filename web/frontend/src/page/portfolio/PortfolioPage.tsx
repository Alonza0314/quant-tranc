import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import PageLayout from '../../components/pageLayout/PageLayout'
import Button from '../../components/button/button'
import StatsCard from '../../components/stats/stats-card'
import MarketStatus from '../../components/marketStatus/MarketStatus'
import HoldingModal, { type HoldingDraft } from '../../components/holdingModal/HoldingModal'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { useStrategies } from '../../hooks/useStrategies'
import { useLiveQuotes } from '../../hooks/useLiveQuotes'
import { api, extractErrorMessage } from '../../apiClient'
import type { HoldingRecommendation } from '../../api'
import { money, price, shares, signedMoney, signedPct, toneOf } from '../../format'
import styles from './portfolio-page.module.css'

export default function PortfolioPage() {
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()
  const strategies = useStrategies(useCallback((e: unknown) => addError(extractErrorMessage(e, '無法取得策略庫')), [addError]))
  const [holdings, setHoldings] = useState<HoldingRecommendation[] | null>(null)
  const [signalDate, setSignalDate] = useState('')
  const [draft, setDraft] = useState<HoldingDraft | null>(null)

  // bumped to reload after a holding is added or removed
  const [version, setVersion] = useState(0)
  const load = useCallback(() => setVersion((v) => v + 1), [])

  useEffect(() => {
    let alive = true
    api.getRecommendations()
      .then((r) => {
        if (!alive) return
        setHoldings(r.data.recommendations.holdings)
        setSignalDate(r.data.recommendations.date)
      })
      .catch((e) => alive && addError(extractErrorMessage(e, '無法取得持股')))
    return () => {
      alive = false
    }
  }, [addError, version])

  const codes = useMemo(() => [...new Set((holdings ?? []).map((h) => h.code))].sort(), [holdings])
  const live = useLiveQuotes(codes, { onError: (e) => addError(extractErrorMessage(e, '無法取得即時報價')) })
  const quotes = new Map((live.data?.quotes ?? []).map((q) => [q.code, q]))

  const rows = (holdings ?? []).map((h) => {
    const q = quotes.get(h.code)
    const now = q?.price ?? q?.prevClose ?? h.close
    const cost = h.entryPrice * h.shares
    const value = now * h.shares
    return { h, q, now, cost, value, pnl: value - cost }
  })
  const totalCost = rows.reduce((s, r) => s + r.cost, 0)
  const totalValue = rows.reduce((s, r) => s + r.value, 0)
  const todayPnl = rows.reduce((s, r) => s + (r.q?.price != null && r.q.prevClose != null ? (r.q.price - r.q.prevClose) * r.h.shares : 0), 0)
  const sells = rows.filter((r) => r.h.action === 'sell').length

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

  return (
    <PageLayout
      title="我的持股"
      subtitle="在券商 App 成交後記在這裡。現價盤中每 5 秒更新；要不要賣，依每筆持股所屬策略的規則，在每天收盤後判斷。"
      actions={<Button onClick={() => setDraft({ code: '', strategyId: '' })} disabled={strategies.length === 0}>新增持股</Button>}
    >
      {codes.length > 0 && (
        <div className={styles.status}>
          <MarketStatus
            loaded={live.data != null}
            failed={live.failed}
            marketOpen={live.data?.marketOpen}
            refreshSeconds={live.data?.refreshSeconds}
            retrySeconds={live.retrySeconds}
          />
        </div>
      )}

      <div className={styles.stats}>
        <StatsCard title="持股市值" value={money(totalValue)} description={`${rows.length} 筆持股`} />
        <StatsCard title="未實現損益" value={signedMoney(totalValue - totalCost)} tone={toneOf(totalValue - totalCost)} description={`成本 ${money(totalCost)}・${signedPct(totalCost ? totalValue / totalCost - 1 : 0)}（未含手續費與稅）`} />
        <StatsCard title="今日損益" value={signedMoney(todayPnl)} tone={toneOf(todayPnl)} description="以昨收計算" />
        <StatsCard title="待賣出" value={`${sells} 筆`} tone={sells > 0 ? 'up' : undefined} description={signalDate ? `依 ${signalDate} 收盤判斷` : '收盤後判斷'} />
      </div>

      {holdings && holdings.length === 0 && (
        <div className={styles.empty}>
          還沒有持股紀錄。照<Link to="/recommendations">今日推薦</Link>下單後，按「已買進，記錄」，或用右上角「新增持股」手動輸入。
        </div>
      )}

      {rows.length > 0 && (
        <div className={styles.tableWrap}>
          <table className={styles.table}>
            <thead>
              <tr>
                <th>股票</th>
                <th>策略</th>
                <th className={styles.num}>現價</th>
                <th className={styles.num}>成本</th>
                <th className={styles.num}>股數</th>
                <th className={styles.num}>損益</th>
                <th>收盤後判斷</th>
                <th aria-label="操作" />
              </tr>
            </thead>
            <tbody>
              {rows.map(({ h, q, now, pnl, cost }) => (
                <tr key={h.holdingId} className={h.action === 'sell' ? styles.sellRow : undefined}>
                  <td className={styles.nowrap}>
                    <Link to={`/recommendations/${h.strategyId}/${h.code}`}><b>{h.code}</b> {h.name || q?.name}</Link>
                    <div className={styles.sub}>{h.entryDate} 買進</div>
                  </td>
                  <td>
                    <Link to={`/strategies/${h.strategyId}`} className={styles.strategy}>{h.strategyName || h.strategyId}</Link>
                    <div className={styles.sub}>已持有 {h.heldDays} / {h.maxHoldDays} 天</div>
                  </td>
                  <td className={`${styles.num} ${live.flash[h.code] ? styles[`flash_${live.flash[h.code]}`] : ''}`}>
                    <span className={styles[toneOf(q?.change) ?? 'flat']}>{price(now)}</span>
                    <div className={styles.sub}>{q?.changePercent != null ? signedPct(q.changePercent / 100, 2) : ''}</div>
                  </td>
                  <td className={styles.num}>{price(h.entryPrice)}</td>
                  <td className={styles.num}>{shares(h.shares)}</td>
                  <td className={`${styles.num} ${styles[toneOf(pnl) ?? 'flat']}`}>
                    {signedMoney(pnl)}
                    <div>{signedPct(cost ? pnl / cost : 0)}</div>
                  </td>
                  <td className={styles.reason}>
                    {h.action === 'sell' && <span className={styles.sellTag}>賣出</span>}
                    {h.reason}
                    {(h.stopPrice != null || h.takeProfitPrice != null) && (
                      <div className={styles.sub}>
                        {h.stopPrice != null && <>停損 {price(h.stopPrice)}</>}
                        {h.stopPrice != null && h.takeProfitPrice != null && '・'}
                        {h.takeProfitPrice != null && <>停利 {price(h.takeProfitPrice)}</>}
                      </div>
                    )}
                  </td>
                  <td className={styles.num}>
                    <Button variant="secondary" onClick={() => sold(h)}>已賣出</Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <p className={styles.note}>損益用成交價計算，未扣手續費和證交稅；收盤後判斷的報酬已把除權息還原，所以可能和這裡的損益略有不同。</p>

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
