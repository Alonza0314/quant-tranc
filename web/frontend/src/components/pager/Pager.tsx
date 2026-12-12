import Button from '../button/button'
import type { Page } from './paging'
import styles from './pager.module.css'

interface PagerProps {
  page: Page<unknown>
  total: number
  onChange: (page: number) => void
}

// Pager is the "第 1–10 筆，共 57 筆 · « ‹ 第 1 / 6 頁 › »" row under a paged
// table; it renders nothing when everything fits on one page.
export default function Pager({ page, total, onChange }: PagerProps) {
  if (page.pages <= 1) return null
  return (
    <div className={styles.pager}>
      <span className={styles.range}>第 {page.from}–{page.to} 筆，共 {total} 筆</span>
      <div className={styles.controls}>
        <Button variant="secondary" onClick={() => onChange(1)} disabled={page.page === 1}><span aria-label="第一頁">«</span></Button>
        <Button variant="secondary" onClick={() => onChange(page.page - 1)} disabled={page.page === 1}>‹ 上一頁</Button>
        <span className={styles.current}>第 {page.page} / {page.pages} 頁</span>
        <Button variant="secondary" onClick={() => onChange(page.page + 1)} disabled={page.page === page.pages}>下一頁 ›</Button>
        <Button variant="secondary" onClick={() => onChange(page.pages)} disabled={page.page === page.pages}><span aria-label="最後一頁">»</span></Button>
      </div>
    </div>
  )
}
