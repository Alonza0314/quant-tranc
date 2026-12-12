import PageLayout from '../../components/pageLayout/PageLayout'
import MarketStatus from '../../components/marketStatus/MarketStatus'
import IntradayChart from '../../components/intradayChart/IntradayChart'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { usePolling } from '../../hooks/usePolling'
import { api, extractErrorMessage } from '../../apiClient'
import type { MarketIndex, MarketOverviewResponse } from '../../api'
import styles from './home-page.module.css'

const num = (v: number | null | undefined) => (v == null ? '—' : v.toLocaleString('zh-TW', { minimumFractionDigits: 2, maximumFractionDigits: 2 }))
const signed = (v: number | null | undefined, suffix = '') => (v == null ? '—' : `${v > 0 ? '+' : ''}${v.toFixed(2)}${suffix}`)
const tone = (v: number | null | undefined) => (v == null || v === 0 ? styles.flat : v > 0 ? styles.up : styles.down)
// NT$ in 億 (hundred million), how Taiwanese market turnover is quoted
const yi = (v: number | null | undefined) => (v == null ? '—' : `${Math.round(v / 1e8).toLocaleString('zh-TW')} 億`)

function IndexPanel({ index }: { index: MarketIndex }) {
  return (
    <section className={styles.panel} aria-label={index.name}>
      <div className={styles.indexHead}>
        <h3 className={styles.indexName}>{index.name}</h3>
        <span className={styles.indexMeta}>{index.market === 'otc' ? '櫃買中心' : '證交所'} · {index.time}</span>
      </div>
      <div className={styles.value}>
        <b className={tone(index.change)}>{num(index.value)}</b>
        <span className={`${styles.change} ${tone(index.change)}`}>
          {signed(index.change)}{'\u3000'}{signed(index.changePercent, '%')}
        </span>
      </div>
      <IntradayChart series={index.series} prevClose={index.prevClose} />
      <dl className={styles.stats}>
        <div><dt>開盤</dt><dd>{num(index.open)}</dd></div>
        <div><dt>最高</dt><dd className={styles.up}>{num(index.high)}</dd></div>
        <div><dt>最低</dt><dd className={styles.down}>{num(index.low)}</dd></div>
        <div><dt>昨收</dt><dd>{num(index.prevClose)}</dd></div>
        <div><dt>成交金額</dt><dd>{yi(index.turnover)}</dd></div>
      </dl>
    </section>
  )
}

function Tile({ item, note }: { item: MarketIndex, note?: string }) {
  return (
    <div className={styles.tile}>
      <div className={styles.tileName}>{item.name}</div>
      <div className={styles.tileValue}>
        <b className={tone(item.change)}>{num(item.value)}</b>
        <span className={tone(item.change)}>{signed(item.change)}（{signed(item.changePercent, '%')}）</span>
      </div>
      {note && <div className={styles.tileNote}>{note}</div>}
    </div>
  )
}

export default function HomePage() {
  const { errors, successes, addError, removeNotification } = useNotifications()

  const overview = usePolling<MarketOverviewResponse>(
    'market-overview',
    async () => (await api.getMarketOverview()).data,
    {
      nextDelay: (r) => r.refreshSeconds,
      onError: (error) => addError(extractErrorMessage(error, '無法取得大盤資料')),
    },
  )

  const data = overview.data
  const taiex = data?.indexes.find((i) => i.code === 't00')
  const otc = data?.indexes.find((i) => i.code === 'o00')
  const sectors = data?.indexes.filter((i) => i.code !== 't00' && i.code !== 'o00') ?? []
  const futures = data?.futures

  let basis: string | undefined
  if (futures?.value != null && taiex?.value != null) {
    const points = futures.value - taiex.value
    basis = `${points >= 0 ? '正價差' : '逆價差'} ${Math.abs(points).toFixed(0)} 點（期貨減現貨）`
  }

  return (
    <PageLayout
      title="總覽"
      subtitle={(
        <MarketStatus
          loaded={data != null}
          failed={overview.failed}
          marketOpen={data?.marketOpen}
          refreshSeconds={data?.refreshSeconds}
          retrySeconds={overview.retrySeconds}
          quoteTime={taiex ? `${taiex.date} ${taiex.time}` : undefined}
        />
      )}
    >
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

      <div className={styles.indexes}>
        {taiex ? <IndexPanel index={taiex} /> : <div className={styles.skeleton} aria-hidden="true" />}
        {otc ? <IndexPanel index={otc} /> : <div className={styles.skeleton} aria-hidden="true" />}
      </div>

      {(sectors.length > 0 || futures) && (
        <div className={styles.tiles}>
          {sectors.map((s) => <Tile key={s.code} item={s} />)}
          {futures && <Tile item={futures} note={basis} />}
        </div>
      )}


      <p className={styles.note}>
        資料來源：臺灣證券交易所、證券櫃檯買賣中心、臺灣期貨交易所（約延遲 5 秒）。漲紅跌綠。想看個股，在左側輸入代號查詢。
      </p>
    </PageLayout>
  )
}
