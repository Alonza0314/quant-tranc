import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import PageLayout from '../../components/pageLayout/PageLayout'
import Section from '../../components/section/Section'
import Button from '../../components/button/button'
import Switch from '../../components/switch/switch'
import HistoryStatus from '../../components/historyStatus/HistoryStatus'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { useStrategies } from '../../hooks/useStrategies'
import { api, extractErrorMessage } from '../../apiClient'
import type { Settings, StrategyInfo } from '../../api'
import { money } from '../../format'
import styles from './strategies-page.module.css'

function StrategyCard({ strategy, applied }: { strategy: StrategyInfo, applied: boolean }) {
  return (
    <article className={styles.card}>
      <div className={styles.cardHead}>
        <span className={styles.category}>{strategy.category}</span>
        {applied && <span className={styles.applied}>已套用</span>}
      </div>
      <h4 className={styles.cardTitle}>{strategy.name}</h4>
      <p className={styles.summary}>{strategy.summary}</p>
      <dl className={styles.facts}>
        <div><dt>適合</dt><dd>{strategy.fits}</dd></div>
        <div><dt>風險</dt><dd>{strategy.risks}</dd></div>
      </dl>
      <Link to={`/strategies/${strategy.id}`} className={styles.cardLink}>查看規則並模擬 →</Link>
    </article>
  )
}

export default function StrategiesPage() {
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()
  const strategies = useStrategies(useCallback((e: unknown) => addError(extractErrorMessage(e, '無法取得策略庫')), [addError]))
  const [settings, setSettings] = useState<Settings | null>(null)
  const [capital, setCapital] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    api.getSettings()
      .then((r) => {
        setSettings(r.data)
        setCapital(String(r.data.capital))
      })
      .catch((e) => addError(extractErrorMessage(e, '無法取得設定')))
  }, [addError])

  async function save(next: Settings, message: string) {
    setSaving(true)
    try {
      const r = await api.putSettings(next)
      setSettings(r.data)
      setCapital(String(r.data.capital))
      addSuccess(message)
    } catch (e) {
      addError(extractErrorMessage(e, '儲存失敗'))
    } finally {
      setSaving(false)
    }
  }

  const capitalValue = Number(capital)
  const capitalValid = Number.isFinite(capitalValue) && capitalValue > 0
  const byId = new Map(strategies.map((s) => [s.id, s]))
  const allocated = settings?.plans.reduce((sum, p) => sum + p.allocationPct, 0) ?? 0

  return (
    <PageLayout title="策略與模擬" subtitle="設定投入金額，從策略庫挑策略、用過去的資料模擬，滿意再套用到每日推薦。">
      <HistoryStatus />

      {settings && (
        <Section title="資金設定" description="推薦清單會依這筆錢和各策略分到的比例，算出每檔建議買幾股。">
          <div className={styles.capitalRow}>
            <label className={styles.field}>
              總投入金額（新台幣）
              <input
                type="number"
                min="10000"
                step="10000"
                value={capital}
                onChange={(e) => setCapital(e.target.value)}
              />
            </label>
            <Switch
              checked={settings.oddLot}
              onChange={(oddLot) => save({ ...settings, oddLot }, oddLot ? '已開啟零股' : '已關閉零股')}
              label="可以買零股（不足 1,000 股）"
              disabled={saving}
            />
            <Button
              onClick={() => save({ ...settings, capital: capitalValue }, '已更新投入金額')}
              disabled={!capitalValid || saving || capitalValue === settings.capital}
            >
              儲存金額
            </Button>
          </div>
          <p className={styles.note}>
            零股讓小額資金也能分散買多檔；關閉時只建議整張，高價股可能因為預算不夠而建議 0 股。
          </p>
        </Section>
      )}

      {settings && (
        <Section
          title="已套用的策略"
          description={settings.plans.length > 0
            ? `共分配 ${allocated.toFixed(0)}% 的資金，其餘 ${(100 - allocated).toFixed(0)}%（${money(settings.capital * (100 - allocated) / 100)}）保留為現金。`
            : '還沒有套用任何策略。從下面的策略庫挑一個，先模擬看看，再按「套用到每日推薦」。'}
        >
          {settings.plans.length > 0 && (
            <div className={styles.tableWrap}>
              <table className={styles.table}>
                <thead>
                  <tr>
                    <th>策略</th>
                    <th className={styles.num}>資金比例</th>
                    <th className={styles.num}>分到金額</th>
                    <th className={styles.num}>最多持有</th>
                    <th className={styles.num}>每檔約</th>
                    <th aria-label="操作" />
                  </tr>
                </thead>
                <tbody>
                  {settings.plans.map((plan) => {
                    const budget = settings.capital * plan.allocationPct / 100
                    return (
                      <tr key={plan.strategyId}>
                        <td><Link to={`/strategies/${plan.strategyId}`}>{byId.get(plan.strategyId)?.name ?? plan.strategyId}</Link></td>
                        <td className={styles.num}>{plan.allocationPct}%</td>
                        <td className={styles.num}>{money(budget)}</td>
                        <td className={styles.num}>{plan.maxPositions} 檔</td>
                        <td className={styles.num}>{money(budget / plan.maxPositions)}</td>
                        <td className={styles.actions}>
                          <Link to={`/strategies/${plan.strategyId}`} className={styles.textButton}>調整</Link>
                          <button
                            type="button"
                            className={styles.textButton}
                            disabled={saving}
                            onClick={() => save(
                              { ...settings, plans: settings.plans.filter((p) => p.strategyId !== plan.strategyId) },
                              `已停用「${byId.get(plan.strategyId)?.name ?? plan.strategyId}」，已買進的持股仍會照它的規則提醒賣出`,
                            )}
                          >
                            停用
                          </button>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )}
        </Section>
      )}

      <Section
        title="策略庫"
        description="每個策略都附上規則、適合的市場、常見的失敗方式和出處。模擬一律扣手續費（0.1425%）與證交稅（0.3%），在收盤後判斷、隔天開盤成交，不偷看未來。"
      >
        <div className={styles.cards}>
          {strategies.map((s) => (
            <StrategyCard key={s.id} strategy={s} applied={!!settings?.plans.some((p) => p.strategyId === s.id)} />
          ))}
        </div>
        <p className={styles.note}>
          營收成長策略需要每月營收的歷史資料，證交所的開放資料只有最新一期，之後補上資料來源再加入。
        </p>
      </Section>

      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
    </PageLayout>
  )
}
