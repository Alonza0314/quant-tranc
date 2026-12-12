import { NavLink, useNavigate } from 'react-router-dom'
import StockSearch from '../stockSearch/StockSearch'
import styles from './sidebar.module.css'

interface NavItem {
  to: string
  label: string
  // match only this exact path, not its children (e.g. "/")
  end?: boolean
}

interface NavGroup {
  // shown above the group's links; leave empty for the top group
  title?: string
  items: NavItem[]
}

// add pages here; a new group gets its own small heading in the sidebar
const navGroups: NavGroup[] = [
  {
    items: [
      { to: '/', label: '總覽', end: true },
    ],
  },
  {
    title: '每日操作',
    items: [
      { to: '/recommendations', label: '今日推薦' },
      { to: '/portfolio', label: '我的持股' },
    ],
  },
  {
    title: '策略',
    items: [
      { to: '/strategies', label: '策略與模擬' },
    ],
  },
]

function navItemClassName({ isActive }: { isActive: boolean }): string {
  return `${styles.navItem} ${isActive ? styles.navItemActive : ''}`
}

export default function Sidebar() {
  const navigate = useNavigate()

  function handleLogout() {
    localStorage.removeItem('token')
    navigate('/login', { replace: true })
  }

  return (
    <aside className={styles.sidebar}>
      <div>
        <div className={styles.brandRow}>
          <svg className={styles.logo} viewBox="0 0 32 32" aria-hidden="true">
            <rect width="32" height="32" rx="7" fill="#ffffff" />
            <path d="M6 22l6-6 5 4 9-10" fill="none" stroke="#0b5d63" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round" />
            <circle cx="26" cy="10" r="2.4" fill="#c2560c" />
          </svg>
          <div>
            <h1 className={styles.brand}>量化回測實驗室</h1>
            <p className={styles.brandSub}>台股策略與每日推薦</p>
          </div>
        </div>

        <StockSearch />

        {navGroups.map((group, index) => (
          <div key={group.title ?? index}>
            {group.title && <p className={styles.navGroup}>{group.title}</p>}
            <nav className={styles.nav} aria-label={group.title ?? '主選單'}>
              {group.items.map((item) => (
                <NavLink key={item.to} to={item.to} end={item.end} className={navItemClassName}>
                  {item.label}
                </NavLink>
              ))}
            </nav>
          </div>
        ))}
      </div>

      <div className={styles.footer}>
        <p className={styles.market}>台股交易時間 09:00–13:30，訊號於收盤後更新</p>
        <button type="button" className={styles.logout} onClick={handleLogout}>登出</button>
      </div>
    </aside>
  )
}
