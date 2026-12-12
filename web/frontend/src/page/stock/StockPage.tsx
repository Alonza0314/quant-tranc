import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import PageLayout from '../../components/pageLayout/PageLayout'
import MarketStatus from '../../components/marketStatus/MarketStatus'
import IntradayChart from '../../components/intradayChart/IntradayChart'
import CandleChart from '../../components/candleChart/CandleChart'
import OrderBook from '../../components/orderBook/OrderBook'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { usePolling } from '../../hooks/usePolling'
import { useLiveQuotes } from '../../hooks/useLiveQuotes'
import { api, extractErrorMessage } from '../../apiClient'
import type { DailyBar, StockDetailResponse, StockIntradayResponse } from '../../api'
import styles from './stock-page.module.css'

const DETAIL_REFRESH_SECONDS = 30 * 60

const num = (v: number | null | undefined) => (v == null ? '—' : v.toLocaleString('zh-TW', { minimumFractionDigits: 2, maximumFractionDigits: 2 }))
const ratio = (v: number | null | undefined, suffix = '') => (v == null ? '—' : `${v.toFixed(2)}${suffix}`)
const signed = (v: number | null | undefined, suffix = '') => (v == null ? '—' : `${v > 0 ? '+' : ''}${v.toFixed(2)}${suffix}`)
const tone = (v: number | null | undefined) => (v == null || v === 0 ? styles.flat : v > 0 ? styles.up : styles.down)
const yi = (v: number | null | undefined) => (v == null ? '—' : `${(v / 1e8).toLocaleString('zh-TW', { maximumFractionDigits: 2 })} 億`)

function statusOf(error: unknown): number | undefined {
  return (error as { response?: { status?: number } })?.response?.status
}

// the route keys StockView by code, so switching stocks starts from a clean state
export default function StockPage() {
  const { code = '' } = useParams()
  const normalized = code.toUpperCase()
  return <StockView key={normalized} code={normalized} />
}

function StockView({ code }: { code: string }) {
  const { errors, successes, addError, removeNotification } = useNotifications()
  const [missing, setMissing] = useState(false)

  const onError = (fallback: string) => (error: unknown) => {
    if (statusOf(error) === 404 || statusOf(error) === 400) {
      setMissing(true)
      return
    }
    addError(extractErrorMessage(error, fallback))
  }

  const quotes = useLiveQuotes(missing ? [] : [code], {
    onError: onError('無法取得即時報價'),
    onNotFound: () => setMissing(true),
  })
  const detail = usePolling<StockDetailResponse>(
    `detail-${code}`,
    async () => (await api.getStockDetail(code)).data,
    { nextDelay: () => DETAIL_REFRESH_SECONDS, onError: onError('無法取得個股資料'), paused: missing },
  )
  const intraday = usePolling<StockIntradayResponse>(
    `intraday-${code}`,
    async () => (await api.getStockIntraday(code)).data,
    { nextDelay: (r) => r.refreshSeconds, onError: onError('無法取得盤中走勢'), paused: missing },
  )

  if (missing) {
    return (
      <PageLayout title={code} subtitle="個股資料">
        <div className={styles.missing}>
          <p>找不到股票代號 {code}，請確認是上市或上櫃的股票、ETF。</p>
          <Link to="/">回到總覽</Link>
        </div>
      </PageLayout>
    )
  }

  const q = quotes.data?.quotes[0]
  const d = detail.data

  // during the session, today's bar is built from the live quote
  let bars: DailyBar[] = d?.daily ?? []
  let liveIndex: number | undefined
  const last = bars[bars.length - 1]
  if (q && q.traded && q.open != null && q.high != null && q.low != null && q.price != null && (!last || q.date > last.date)) {
    bars = [...bars, { date: q.date, open: q.open, high: q.high, low: q.low, close: q.price, volume: q.volume }]
    liveIndex = bars.length - 1
  }

  const name = q?.name ?? d?.name ?? code
  const marketLabel = (q?.market ?? d?.market) === 'otc' ? '上櫃' : '上市'
  const industry = d?.industry || (d && !d.profile ? 'ETF／基金' : '')

  return (
    <PageLayout
      title={`${name} ${code}`}
      subtitle={(
        <>
          {marketLabel}{industry && ` · ${industry}`}{'　'}
          <MarketStatus
            loaded={quotes.data != null}
            failed={quotes.failed}
            marketOpen={quotes.data?.marketOpen}
            refreshSeconds={quotes.data?.refreshSeconds}
            retrySeconds={quotes.retrySeconds}
            quoteTime={q ? `${q.date} ${q.time}` : undefined}
          />
        </>
      )}
    >
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

      <div className={styles.top}>
        <section className={styles.panel} aria-label="即時價格與今日走勢">
          {q ? (
            <div className={styles.price}>
              <b className={tone(q.change)}>{num(q.price)}</b>
              <span className={`${styles.change} ${tone(q.change)}`}>{signed(q.change)}{'　'}{signed(q.changePercent, '%')}</span>
              {q.price != null && q.price === q.limitUp && <span className={styles.badge} style={{ background: 'var(--up)' }}>漲停</span>}
              {q.price != null && q.price === q.limitDown && <span className={styles.badge} style={{ background: 'var(--down)' }}>跌停</span>}
            </div>
          ) : <div className={styles.price}><b className={styles.flat}>—</b></div>}

          {intraday.data
            ? <IntradayChart series={intraday.data.series} prevClose={intraday.data.prevClose} height={240} />
            : <div className={styles.skeleton} style={{ height: 240 }} aria-hidden="true" />}
          <p className={styles.chartNote}>走勢圖來自 Yahoo Finance，約延遲 20 分鐘；上方價格與五檔為證交所即時資料。</p>

          <dl className={styles.stats}>
            <div><dt>開盤</dt><dd>{num(q?.open)}</dd></div>
            <div><dt>最高</dt><dd className={styles.up}>{num(q?.high)}</dd></div>
            <div><dt>最低</dt><dd className={styles.down}>{num(q?.low)}</dd></div>
            <div><dt>昨收</dt><dd>{num(q?.prevClose)}</dd></div>
            <div><dt>漲停</dt><dd className={styles.up}>{num(q?.limitUp)}</dd></div>
            <div><dt>跌停</dt><dd className={styles.down}>{num(q?.limitDown)}</dd></div>
            <div><dt>成交量</dt><dd>{q ? `${q.volume.toLocaleString('zh-TW')} 張` : '—'}</dd></div>
          </dl>
        </section>

        <section className={styles.panel} aria-label="五檔掛單">
          <h3 className={styles.panelTitle}>五檔掛單<span>即時</span></h3>
          {q ? <OrderBook bids={q.bids} asks={q.asks} prevClose={q.prevClose} /> : <p className={styles.muted}>載入中…</p>}
        </section>
      </div>

      <section className={`${styles.panel} ${styles.daily}`} aria-label="日 K 線">
        <h3 className={styles.panelTitle}>日 K 線<span>近四個月，含 5 日與 20 日均線</span></h3>
        {d ? <CandleChart bars={bars} liveIndex={liveIndex} /> : <div className={styles.skeleton} aria-hidden="true" />}
      </section>

      <div className={styles.facts}>
        <section className={styles.panel} aria-label="估值">
          <h3 className={styles.panelTitle}>估值{d?.valuation && <span>資料日期 {d.valuation.date}</span>}</h3>
          {!d ? <p className={styles.muted}>載入中…</p> : !d.valuation ? (
            <p className={styles.muted}>交易所沒有提供這檔的本益比資料（ETF 或虧損公司通常沒有）。</p>
          ) : (
            <dl className={styles.ratios}>
              <div>
                <dt>本益比</dt><dd>{ratio(d.valuation.pe, ' 倍')}</dd>
                <p>股價 ÷ 近四季每股盈餘。越低代表用越少的錢買到一元獲利，但要和同產業比較。</p>
              </div>
              <div>
                <dt>殖利率</dt><dd>{ratio(d.valuation.dividendYield, '%')}</dd>
                <p>最近一年現金股利 ÷ 股價，類似存股的年利率。</p>
              </div>
              <div>
                <dt>股價淨值比</dt><dd>{ratio(d.valuation.pb, ' 倍')}</dd>
                <p>股價 ÷ 每股淨值。低於 1 表示市價比帳面價值還便宜。</p>
              </div>
            </dl>
          )}
        </section>

        <section className={styles.panel} aria-label="公司資料">
          <h3 className={styles.panelTitle}>公司資料</h3>
          {!d ? <p className={styles.muted}>載入中…</p> : !d.profile ? (
            <p className={styles.muted}>這檔是 ETF 或基金，沒有公司基本資料。</p>
          ) : (
            <dl className={styles.profile}>
              <dt>公司名稱</dt><dd>{d.profile.fullName}</dd>
              <dt>產業</dt><dd>{d.industry || '—'}</dd>
              <dt>董事長</dt><dd>{d.profile.chairman || '—'}</dd>
              <dt>實收資本額</dt><dd>{yi(d.profile.capital)}</dd>
              <dt>成立日期</dt><dd>{d.profile.foundedOn ?? '—'}</dd>
              <dt>{marketLabel}日期</dt><dd>{d.profile.listedOn ?? '—'}</dd>
              <dt>地址</dt><dd>{d.profile.address || '—'}</dd>
              <dt>網站</dt>
              <dd>{d.profile.website ? <a href={d.profile.website} target="_blank" rel="noreferrer">{d.profile.website}</a> : '—'}</dd>
            </dl>
          )}
        </section>
      </div>

      <p className={styles.note}>
        資料來源：即時報價與五檔來自臺灣證券交易所；盤中走勢來自 Yahoo Finance（約延遲 20 分鐘）；日 K、估值與公司資料來自證交所、櫃買中心開放資料。
      </p>
    </PageLayout>
  )
}
