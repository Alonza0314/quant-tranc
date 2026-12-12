import { useState, type FormEvent } from 'react'
import Button from '../../components/button/button'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, extractErrorMessage } from '../../apiClient'
import { useNavigate } from 'react-router-dom'
import styles from './login-page.module.css'

export default function LoginPage() {
  const navigate = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [isLoading, setIsLoading] = useState(false)

  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setIsLoading(true)

    try {
      const response = await api.login({ username, password })
      const token = response.data.token || ''
      localStorage.setItem('token', token)
      addSuccess(response.data.message || '登入成功')
      navigate('/', { replace: true })
    } catch (error: unknown) {
      addError(extractErrorMessage(error, '登入失敗'))
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className={styles.page}>
      <NotificationContainer
        errors={errors}
        successes={successes}
        onClose={removeNotification}
      />

      <section className={styles.hero}>
        <div>
          <h1 className={styles.heroTitle}>量化回測實驗室</h1>
          <p className={styles.heroText}>把交易想法寫成規則，用歷史資料檢驗；每天收盤後產生訊號，隔天由你手動下單。</p>
        </div>
        <svg className={styles.chart} viewBox="0 0 480 220" aria-hidden="true">
          <path d="M0 200 L480 200" stroke="rgba(255,255,255,.25)" />
          <path d="M0 170 L40 160 L80 172 L120 140 L160 150 L200 118 L240 128 L280 96 L320 104 L360 70 L400 84 L440 48 L480 40" fill="none" stroke="#ffffff" strokeWidth="3" strokeLinejoin="round" />
          <path d="M0 170 L40 166 L80 176 L120 160 L160 168 L200 150 L240 158 L280 140 L320 150 L360 128 L400 136 L440 118 L480 112" fill="none" stroke="rgba(255,255,255,.5)" strokeWidth="2" strokeDasharray="6 5" />
          <path d="M120 152 l7 12 h-14z" fill="#f0914a" />
          <path d="M280 108 l7 12 h-14z" fill="#f0914a" />
          <path d="M440 60 l7 12 h-14z" fill="#f0914a" />
        </svg>
        <p className={styles.heroFoot}>本系統僅供個人學習與紀錄，不構成投資建議。</p>
      </section>

      <main className={styles.formSide}>
        <div className={styles.card}>
          <div className={styles.headerBlock}>
            <h2 className={styles.title}>登入</h2>
            <p className={styles.subtitle}>查看今天收盤後的交易訊號。</p>
          </div>

          <form className={styles.form} onSubmit={handleSubmit}>
            <label className={styles.label} htmlFor="username">帳號</label>
            <input
              id="username"
              className={styles.input}
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              autoComplete="username"
              required
            />

            <label className={styles.label} htmlFor="password">密碼</label>
            <input
              id="password"
              type="password"
              className={styles.input}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              autoComplete="current-password"
              required
            />

            <div className={styles.actionRow}>
              <Button type="submit" disabled={isLoading}>
                {isLoading ? '登入中…' : '登入'}
              </Button>
            </div>
          </form>
        </div>
      </main>
    </div>
  )
}
