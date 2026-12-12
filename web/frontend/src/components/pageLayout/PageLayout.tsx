import Sidebar from '../sidebar/Sidebar'
import styles from './page-layout.module.css'

interface PageLayoutProps {
  title: string
  subtitle?: React.ReactNode
  // buttons or filters shown at the right of the title
  actions?: React.ReactNode
  children: React.ReactNode
}

export default function PageLayout({ title, subtitle, actions, children }: PageLayoutProps) {
  return (
    <div className={styles.layout}>
      <Sidebar />

      <main className={styles.content}>
        <div className={styles.inner}>
          <header className={styles.header}>
            <div>
              <h2 className={styles.title}>{title}</h2>
              {subtitle && <p className={styles.subtitle}>{subtitle}</p>}
            </div>
            {actions && <div className={styles.actions}>{actions}</div>}
          </header>
          {children}
        </div>
      </main>
    </div>
  )
}
