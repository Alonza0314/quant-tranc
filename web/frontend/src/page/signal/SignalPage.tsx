import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import PageLayout from '../../components/pageLayout/PageLayout'
import Section from '../../components/section/Section'
import Button from '../../components/button/button'
import StatsCard from '../../components/stats/stats-card'
import PriceChart, { type PriceMarker } from '../../components/priceChart/PriceChart'
import HoldingModal, { type HoldingDraft } from '../../components/holdingModal/HoldingModal'
import Pager from '../../components/pager/Pager'
import { pageOf } from '../../components/pager/paging'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { useStrategies } from '../../hooks/useStrategies'
import { api, extractErrorMessage } from '../../apiClient'
import type { SignalDetail } from '../../api'
import { money, pct, price, shares, signedPct, toneOf } from '../../format'
import styles from './signal-page.module.css'

const STATUS: Record<SignalDetail['status'], { label: string, headline: string, tone: string }> = {
  buy: { label: '買進', headline: '建議下一個交易日開盤買進', tone: 'buy' },
  backup: { label: '候補', headline: '候補：前面推薦的股票買不到或你不想買時，再考慮這檔', tone: 'backup' },
  sell: { label: '賣出', headline: '建議下一個交易日開盤賣出', tone: 'sell' },
  hold: { label: '續抱', headline: '繼續持有，不用動作', tone: 'hold' },
  match: { label: '符合條件', headline: '今天符合這個策略的進場條件', tone: 'backup' },
  none: { label: '沒有訊號', headline: '今天不是這個策略的買進訊號', tone: 'none' },
}

const TRADES_PER_PAGE = 10

export default function SignalPage() {
  const { strategyId = '', code = '' } = useParams()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()
  const strategies = useStrategies(useCallback((e: unknown) => addError(extractErrorMessage(e, '無法取得策略庫')), [addError]))
  const [d, setD] = useState<SignalDetail | null>(null)
  const [failed, setFailed] = useState(false)
  const [version, setVersion] = useState(0)
  const [draft, setDraft] = useState<HoldingDraft | null>(null)
  const [tradePage, setTradePage] = useState(1)

  useEffect(() => {
    let live = true
    api.getSignalDetail(strategyId, code)
      .then((r) => {
        if (!live) return
        setD(r.data)
        setFailed(false)
      })
      .catch((e) => {
        if (!live) return
        setFailed(true)
        addError(extractErrorMessage(e, '無法取得推薦詳情'))
      })
    return () => {
      live = false
    }
  }, [strategyId, code, version, addError])

  const markers = useMemo<PriceMarker[]>(() => (d?.past?.trades ?? []).flatMap((t) => {
    const out: PriceMarker[] = [{ date: t.entryDate, kind: 'buy', price: t.entryPrice }]
    if (t.exitDate) out.push({ date: t.exitDate, kind: 'sell', price: t.exitPrice })
    return out
  }), [d])
  const trades = useMemo(() => pageOf(d?.past?.trades ?? [], tradePage, TRADES_PER_PAGE), [d, tradePage])

  const back = <Link to="/recommendations" className={styles.back}>← 回今日推薦</Link>

  if (!d) {
    return (
      <PageLayout title={code} subtitle="推薦詳情" actions={back}>
        {failed ? <p className={styles.note}>讀取失敗，請回上一頁再試一次。</p> : <div className={styles.skeleton} aria-hidden="true" />}
        <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
      </PageLayout>
    )
  }

  const status = STATUS[d.status]
  const h = d.holding
  const past = d.past
  const canRecord = d.status === 'buy' || d.status === 'backup' || d.status === 'match'

  return (
    <PageLayout
      title={`${d.name} ${d.code}`}
      subtitle={<>{d.market === 'otc' ? '上櫃' : '上市'} · <Link to={`/strategies/${d.strategyId}`} className={styles.subLink}>{d.strategyName}</Link> · 依 {d.date} 收盤</>}
      actions={back}
    >
      <div className={`${styles.verdict} ${styles[status.tone]}`}>
        <span className={styles.badge}>{status.label}</span>
        <div>
          <h3 className={styles.headline}>{status.headline}</h3>
          <p className={styles.reason}>{d.reason}</p>
          {d.metrics.length > 0 && (
            <ul className={styles.chips}>
              {d.metrics.map((m) => <li key={m.label}><span>{m.label}</span> {m.value}</li>)}
            </ul>
          )}
          {d.rank > 0 && <p className={styles.sub}>今天全市場有 {d.matches} 檔符合條件，這檔排第 {d.rank}。</p>}
          {!d.planApplied && (
            <p className={styles.sub}>
              這個策略還沒套用到每日推薦，以下用預設參數計算。可以到<Link to={`/strategies/${d.strategyId}`}>策略頁</Link>調整並套用。
            </p>
          )}
        </div>
      </div>

      <div className={styles.cards}>
        <StatsCard title="收盤價" value={price(d.close)} description={d.date} />
        {d.order && (
          <StatsCard
            title="建議買進"
            value={d.order.shares > 0 ? shares(d.order.shares) : '—'}
            description={d.order.shares > 0
              ? `約 ${money(d.order.amount)}，每檔預算 ${money(d.order.perPosition)}`
              : `每檔預算 ${money(d.order.perPosition)} 買不到一${d.order.oddLot ? '股' : '張'}`}
          />
        )}
        {h && (
          <>
            <StatsCard title="你的買進價" value={price(h.entryPrice)} description={`${h.entryDate} 買進 ${shares(h.shares)}`} />
            <StatsCard title="目前報酬" value={signedPct(h.return)} tone={toneOf(h.return)} description={`已持有 ${h.heldDays} / ${h.maxHoldDays} 個交易日（已還原除權息）`} />
          </>
        )}
      </div>
      {canRecord && (
        <div className={styles.actions}>
          <Button onClick={() => setDraft({ code: d.code, name: d.name, strategyId: d.strategyId, entryPrice: d.close, shares: d.order?.shares || undefined })}>
            已買進，記錄
          </Button>
          <Link to={`/stock/${d.code}`} className={styles.link}>看個股資料與即時報價 →</Link>
        </div>
      )}
      {!canRecord && (
        <div className={styles.actions}>
          <Link to={`/stock/${d.code}`} className={styles.link}>看個股資料與即時報價 →</Link>
        </div>
      )}

      <Section title="價格走勢" description="近 120 個交易日，已還原除權息，虛線是出場價位。三角形是這個策略過去在這檔股票的買賣點。">
        <PriceChart points={d.chart} levels={d.levels} markers={markers} />
      </Section>

      <div className={styles.columns}>
        <Section title={h ? '出場計畫' : '買進後怎麼出場'}>
          <ul className={styles.list}>
            {d.exitPlan.map((line) => <li key={line}>{line}</li>)}
          </ul>
        </Section>
        <Section
          title="策略規則"
          actions={<Link to={`/strategies/${d.strategyId}`} className={styles.link}>完整說明與模擬 →</Link>}
        >
          <ol className={styles.list}>
            {d.rules.map((line) => <li key={line}>{line}</li>)}
          </ol>
        </Section>
      </div>

      <Section
        title={`這個策略過去在 ${d.name} 的表現`}
        description={past
          ? `從 ${past.startDate} 開始，只交易這一檔股票的模擬，含手續費和證交稅。用來看這個策略在這檔股票上準不準，不代表未來。`
          : '歷史資料還不夠長，等下載完成後再看。'}
      >
        {past && (
          <>
            <div className={styles.cards}>
              <StatsCard title="完成交易" value={`${past.closed} 筆`} description={past.trades.length > past.closed ? '另有 1 筆仍持有' : undefined} />
              <StatsCard title="勝率" value={past.closed ? pct(past.wins / past.closed, 0) : '—'} description={`${past.wins} 筆賺錢`} />
              <StatsCard title="平均每筆報酬" value={past.closed ? signedPct(past.avgReturn) : '—'} tone={toneOf(past.closed ? past.avgReturn : 0)} />
              <StatsCard title="平均持有" value={past.closed ? `${past.avgHold.toFixed(1)} 天` : '—'} description="交易日" />
            </div>
            {past.closed > 0 && past.closed < 5 && (
              <p className={styles.caution}>只有 {past.closed} 筆完成的交易，樣本太少，參考就好。</p>
            )}
            {past.trades.length === 0 ? (
              <p className={styles.note}>這段期間這個策略從沒買過這檔股票。</p>
            ) : (
              <>
                <div className={styles.tableWrap}>
                  <table className={styles.table}>
                    <thead>
                      <tr>
                        <th>買進</th>
                        <th>賣出</th>
                        <th className={styles.num}>報酬</th>
                        <th>為什麼買 / 為什麼賣</th>
                      </tr>
                    </thead>
                    <tbody>
                      {trades.items.map((t) => (
                        <tr key={t.entryDate}>
                          <td className={styles.nowrap}>{t.entryDate}<div className={styles.sub}>{price(t.entryPrice)}</div></td>
                          <td className={styles.nowrap}>
                            {t.exitDate || <span className={styles.open}>仍持有</span>}
                            <div className={styles.sub}>{price(t.exitPrice)}</div>
                          </td>
                          <td className={`${styles.num} ${styles[toneOf(t.return) ?? 'flat']}`}>
                            {signedPct(t.return)}
                            <div className={styles.sub}>{t.holdDays} 天</div>
                          </td>
                          <td className={styles.why}>
                            {t.entryReason}
                            {t.exitReason && <div className={styles.sub}>{t.exitReason}</div>}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                <Pager page={trades} total={past.trades.length} onChange={setTradePage} />
              </>
            )}
          </>
        )}
      </Section>

      <HoldingModal
        draft={draft}
        strategies={strategies}
        onClose={() => setDraft(null)}
        onSaved={(saved) => {
          setDraft(null)
          addSuccess(`已記錄 ${saved.code} ${saved.name}，之後每天收盤後會依「${d.strategyName}」判斷要不要賣`)
          setVersion((v) => v + 1)
        }}
      />
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
    </PageLayout>
  )
}
