import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import PageLayout from '../../components/pageLayout/PageLayout'
import Section from '../../components/section/Section'
import Button from '../../components/button/button'
import Switch from '../../components/switch/switch'
import StatsCard from '../../components/stats/stats-card'
import EquityChart from '../../components/equityChart/EquityChart'
import HistoryStatus from '../../components/historyStatus/HistoryStatus'
import Pager from '../../components/pager/Pager'
import { pageOf } from '../../components/pager/paging'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { useStrategies } from '../../hooks/useStrategies'
import { api, extractErrorMessage } from '../../apiClient'
import type { Settings, SimulateResponse, StrategyInfo, StrategyParam } from '../../api'
import { money, pct, price, shares, signedPct, toneOf } from '../../format'
import styles from './strategy-page.module.css'

type Params = Record<string, number>

const PERIODS = [
  { days: 125, label: '近半年' },
  { days: 250, label: '近 1 年' },
  { days: 500, label: '近 2 年' },
  { days: 10000, label: '全部資料' },
]

const TRADES_PER_PAGE = 15

function defaults(strategy: StrategyInfo): Params {
  return Object.fromEntries(strategy.params.map((p) => [p.key, p.default]))
}

function ParamInput({ param, value, onChange }: { param: StrategyParam, value: number, onChange: (v: number) => void }) {
  const isSwitch = param.min === 0 && param.max === 1 && param.step === 1
  if (isSwitch) {
    return (
      <div className={styles.param}>
        <Switch checked={value >= 0.5} onChange={(on) => onChange(on ? 1 : 0)} label={param.label} />
        {param.help && <p className={styles.paramHelp}>{param.help}</p>}
      </div>
    )
  }
  return (
    <label className={styles.param}>
      <span className={styles.paramLabel}>
        {param.label}
        <span className={styles.paramValue}>
          <input
            type="number"
            min={param.min}
            max={param.max}
            step={param.step}
            value={value}
            onChange={(e) => onChange(Number(e.target.value))}
          />
          {param.unit}
        </span>
      </span>
      <input
        type="range"
        min={param.min}
        max={param.max}
        step={param.step}
        value={value}
        onChange={(e) => onChange(Number(e.target.value))}
        aria-label={param.label}
      />
      {param.help && <span className={styles.paramHelp}>{param.help}</span>}
    </label>
  )
}

function Verdict({ result }: { result: SimulateResponse['result'] }) {
  const m = result.metrics
  const beat = m.totalReturn - m.benchmarkReturn
  const parts = [
    `從 ${result.startDate} 到 ${result.endDate}，這個策略${m.totalReturn >= 0 ? '賺了' : '賠了'} ${pct(Math.abs(m.totalReturn))}`,
    `同期買進持有 0050 是 ${signedPct(m.benchmarkReturn)}，${beat >= 0 ? '贏' : '輸'}了 ${pct(Math.abs(beat))}。`,
  ]
  let caution = ''
  if (m.trades < 20) caution = `只有 ${m.trades} 筆完成的交易，樣本太少，結果可能是運氣。`
  else if (m.maxDrawdown < m.benchmarkMaxDrawdown - 0.05) caution = `最大回撤 ${pct(m.maxDrawdown)} 比 0050 深，過程會比較難熬。`
  return (
    <p className={styles.verdict}>
      {parts.join('，')}
      {caution && <span className={styles.caution}> {caution}</span>}
    </p>
  )
}

export default function StrategyPage() {
  const { id = '' } = useParams()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()
  const strategies = useStrategies(useCallback((e: unknown) => addError(extractErrorMessage(e, '無法取得策略庫')), [addError]))
  const strategy = strategies.find((s) => s.id === id)
  const [settings, setSettings] = useState<Settings | null>(null)

  useEffect(() => {
    api.getSettings().then((r) => setSettings(r.data)).catch((e) => addError(extractErrorMessage(e, '無法取得設定')))
  }, [addError])

  if (strategies.length > 0 && !strategy) {
    return (
      <PageLayout title="找不到策略">
        <p>沒有代號為「{id}」的策略。<Link to="/strategies">回策略庫</Link></p>
      </PageLayout>
    )
  }
  if (!strategy || !settings) {
    return <PageLayout title="策略">{null}</PageLayout>
  }
  return (
    <>
      <StrategyView key={strategy.id} strategy={strategy} settings={settings} onSettings={setSettings} addError={addError} addSuccess={addSuccess} />
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
    </>
  )
}

interface ViewProps {
  strategy: StrategyInfo
  settings: Settings
  onSettings: (s: Settings) => void
  addError: (m: string) => void
  addSuccess: (m: string) => void
}

function StrategyView({ strategy, settings, onSettings, addError, addSuccess }: ViewProps) {
  const plan = settings.plans.find((p) => p.strategyId === strategy.id)
  const [params, setParams] = useState<Params>(() => ({ ...defaults(strategy), ...(plan?.params ?? {}) }))
  const [capital, setCapital] = useState(String(settings.capital))
  const [maxPositions, setMaxPositions] = useState(String(plan?.maxPositions ?? 5))
  const [oddLot, setOddLot] = useState(settings.oddLot)
  const [days, setDays] = useState(250)
  const [running, setRunning] = useState(false)
  const [sim, setSim] = useState<SimulateResponse | null>(null)
  const [tradePage, setTradePage] = useState(1)

  const othersAllocated = settings.plans.filter((p) => p.strategyId !== strategy.id).reduce((s, p) => s + p.allocationPct, 0)
  const [allocation, setAllocation] = useState(String(plan?.allocationPct ?? Math.min(50, 100 - othersAllocated)))
  const [saving, setSaving] = useState(false)

  const capitalValue = Number(capital)
  const positionsValue = Number(maxPositions)
  const allocationValue = Number(allocation)
  const simValid = capitalValue > 0 && Number.isInteger(positionsValue) && positionsValue >= 1 && positionsValue <= 50

  const run = useCallback(async () => {
    setRunning(true)
    try {
      const r = await api.simulateStrategy(strategy.id, { params, capital: capitalValue, maxPositions: positionsValue, oddLot, days })
      setSim(r.data)
      setTradePage(1)
    } catch (e) {
      addError(extractErrorMessage(e, '模擬失敗'))
    } finally {
      setRunning(false)
    }
  }, [strategy.id, params, capitalValue, positionsValue, oddLot, days, addError])

  async function apply() {
    setSaving(true)
    try {
      const next: Settings = {
        ...settings,
        plans: [
          ...settings.plans.filter((p) => p.strategyId !== strategy.id),
          { strategyId: strategy.id, allocationPct: allocationValue, maxPositions: positionsValue, params },
        ],
      }
      const r = await api.putSettings(next)
      onSettings(r.data)
      addSuccess(`已套用「${strategy.name}」，今日推薦會用它的規則挑股票`)
    } catch (e) {
      addError(extractErrorMessage(e, '套用失敗'))
    } finally {
      setSaving(false)
    }
  }

  const result = sim?.result
  const m = result?.metrics
  const rules = sim?.rules ?? strategy.rules
  const trades = useMemo(() => pageOf(result?.trades ?? [], tradePage, TRADES_PER_PAGE), [result, tradePage])
  const applyValid = simValid && allocationValue > 0 && allocationValue + othersAllocated <= 100 && positionsValue <= 20

  return (
    <PageLayout
      title={strategy.name}
      subtitle={<><span className={styles.category}>{strategy.category}</span> {strategy.summary}</>}
      actions={<Link to="/strategies" className={styles.back}>← 策略庫</Link>}
    >
      <HistoryStatus needDays={days < 10000 ? days + 150 : 0} />

      <div className={styles.columns}>
        <Section title="規則" description="依你目前的參數，策略每天收盤後這樣判斷：">
          <ol className={styles.rules}>
            {rules.map((rule) => <li key={rule}>{rule}</li>)}
          </ol>
          <dl className={styles.facts}>
            <div><dt>適合</dt><dd>{strategy.fits}</dd></div>
            <div><dt>風險</dt><dd>{strategy.risks}</dd></div>
            <div>
              <dt>出處</dt>
              <dd>
                <ul className={styles.sources}>
                  {strategy.sources.map((s) => (
                    <li key={s.url}><a href={s.url} target="_blank" rel="noreferrer">{s.title}</a></li>
                  ))}
                </ul>
              </dd>
            </div>
          </dl>
        </Section>

        <Section
          title="參數"
          actions={<button type="button" className={styles.textButton} onClick={() => setParams(defaults(strategy))}>恢復預設</button>}
        >
          <div className={styles.params}>
            {strategy.params.map((p) => (
              <ParamInput key={p.key} param={p} value={params[p.key] ?? p.default} onChange={(v) => setParams((prev) => ({ ...prev, [p.key]: v }))} />
            ))}
          </div>
        </Section>
      </div>

      <Section title="模擬" description="用過去的真實收盤資料跑一遍：收盤後判斷、隔天開盤成交，扣手續費與證交稅，股利會再投入。">
        <div className={styles.simForm}>
          <label className={styles.field}>
            模擬資金
            <input type="number" min="10000" step="10000" value={capital} onChange={(e) => setCapital(e.target.value)} />
          </label>
          <label className={styles.field}>
            最多同時持有
            <input type="number" min="1" max="50" step="1" value={maxPositions} onChange={(e) => setMaxPositions(e.target.value)} />
          </label>
          <label className={styles.field}>
            期間
            <select value={days} onChange={(e) => setDays(Number(e.target.value))}>
              {PERIODS.map((p) => <option key={p.days} value={p.days}>{p.label}</option>)}
            </select>
          </label>
          <Switch checked={oddLot} onChange={setOddLot} label="可買零股" />
          <Button onClick={run} disabled={!simValid || running}>{running ? '模擬中…' : '開始模擬'}</Button>
        </div>
        <p className={styles.note}>資金平均分成「最多同時持有」份，每檔用一份；某天符合條件的股票比空位多時，依策略的排序挑前面的。</p>

        {result && m && (
          <div className={styles.result}>
            <Verdict result={result} />
            <div className={styles.metrics}>
              <StatsCard title="總報酬" value={signedPct(m.totalReturn)} tone={toneOf(m.totalReturn)} description={`0050：${signedPct(m.benchmarkReturn)}`} />
              <StatsCard title="年化報酬" value={signedPct(m.cagr)} tone={toneOf(m.cagr)} description={`0050：${signedPct(m.benchmarkCagr)}`} />
              <StatsCard title="最大回撤" value={pct(m.maxDrawdown)} description={`從高點最多跌多少；0050：${pct(m.benchmarkMaxDrawdown)}`} />
              <StatsCard title="夏普值" value={m.sharpe.toFixed(2)} description="每承擔一分波動換到的報酬，1 以上算好" />
              <StatsCard title="勝率" value={m.trades ? pct(m.winRate, 0) : '—'} description={`${m.trades} 筆完成的交易`} />
              <StatsCard title="平均持有" value={m.trades ? `${m.avgHoldDays.toFixed(1)} 天` : '—'} description={`平均資金使用率 ${pct(m.exposure, 0)}`} />
              <StatsCard title="交易成本" value={money(m.costs)} description="手續費加證交稅" />
            </div>
            <div className={styles.chart}>
              <EquityChart
                base={capitalValue}
                series={[
                  { label: strategy.name, points: result.equity, main: true },
                  { label: '買進持有 0050', points: result.benchmark },
                ]}
              />
            </div>

            <h4 className={styles.subTitle}>交易紀錄</h4>
            {result.trades.length === 0 ? (
              <p className={styles.note}>這段期間沒有任何股票符合進場條件。</p>
            ) : (
              <>
                <div className={styles.tableWrap}>
                  <table className={styles.table}>
                    <thead>
                      <tr>
                        <th>股票</th>
                        <th>買進</th>
                        <th>賣出</th>
                        <th className={styles.num}>股數</th>
                        <th className={styles.num}>報酬</th>
                        <th>為什麼買 / 為什麼賣</th>
                      </tr>
                    </thead>
                    <tbody>
                      {trades.items.map((t) => (
                        <tr key={`${t.code}-${t.entryDate}`}>
                          <td><Link to={`/stock/${t.code}`}>{t.code}</Link> <span className={styles.name}>{t.name}</span></td>
                          <td className={styles.nowrap}>{t.entryDate}<br /><span className={styles.name}>{price(t.entryPrice)}</span></td>
                          <td className={styles.nowrap}>
                            {t.exitDate || <span className={styles.open}>仍持有</span>}
                            <br /><span className={styles.name}>{price(t.exitPrice)}</span>
                          </td>
                          <td className={styles.num}>{shares(t.shares)}</td>
                          <td className={`${styles.num} ${styles[toneOf(t.return) ?? 'flat']}`}>{signedPct(t.return)}</td>
                          <td className={styles.reason}>
                            {t.entryReason}
                            {t.exitReason && <><br /><span className={styles.name}>{t.exitReason}</span></>}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                <Pager page={trades} total={result.trades.length} onChange={setTradePage} />
              </>
            )}
          </div>
        )}
      </Section>

      <Section
        title={plan ? '更新每日推薦的設定' : '套用到每日推薦'}
        description="套用後，每天收盤後會用上面的參數掃描全市場，在「今日推薦」列出要買的股票和原因。"
      >
        <div className={styles.simForm}>
          <label className={styles.field}>
            分配資金比例（%）
            <input type="number" min="1" max={100 - othersAllocated} step="5" value={allocation} onChange={(e) => setAllocation(e.target.value)} />
          </label>
          <div className={styles.applyInfo}>
            {allocationValue > 0 && (
              <>約 {money(settings.capital * allocationValue / 100)}，分成 {positionsValue || '—'} 檔，每檔約 {money(settings.capital * allocationValue / 100 / (positionsValue || 1))}</>
            )}
            {othersAllocated > 0 && <><br />其他策略已分配 {othersAllocated}%，這裡最多 {100 - othersAllocated}%</>}
            {positionsValue > 20 && <><br />每日推薦最多同時持有 20 檔</>}
          </div>
          <Button onClick={apply} disabled={!applyValid || saving}>{saving ? '儲存中…' : plan ? '更新設定' : '套用'}</Button>
        </div>
        <p className={styles.note}>持有檔數用上面「最多同時持有」的值；總資金在策略庫頁面設定（目前 {money(settings.capital)}）。</p>
      </Section>
    </PageLayout>
  )
}
