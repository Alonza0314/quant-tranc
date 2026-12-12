import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import styles from './stock-search.module.css'

// four digits, then up to two more digits or letters: 2330, 00631L, 00400A
export const STOCK_CODE_PATTERN = /^[0-9]{4}[0-9A-Z]{0,2}$/

export default function StockSearch() {
  const navigate = useNavigate()
  const [code, setCode] = useState('')
  const [error, setError] = useState('')

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const normalized = code.trim().toUpperCase()
    if (!STOCK_CODE_PATTERN.test(normalized)) {
      setError('請輸入股票代號，例如 2330')
      return
    }
    setError('')
    setCode('')
    navigate(`/stock/${normalized}`)
  }

  return (
    <>
      <form className={styles.form} onSubmit={handleSubmit} role="search">
        <label htmlFor="stock-search" className="visually-hidden">查詢個股代號</label>
        <input
          id="stock-search"
          className={styles.input}
          value={code}
          onChange={(e) => setCode(e.target.value)}
          placeholder="個股代號"
          autoComplete="off"
          maxLength={6}
        />
        <button type="submit" className={styles.button}>查詢</button>
      </form>
      {error && <p className={styles.error} role="alert">{error}</p>}
    </>
  )
}
