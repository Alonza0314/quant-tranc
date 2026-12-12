import styles from './section.module.css'

interface SectionProps {
  title: string
  description?: React.ReactNode
  // buttons shown at the right of the title
  actions?: React.ReactNode
  children: React.ReactNode
}

// Section is a titled block of a page.
export default function Section({ title, description, actions, children }: SectionProps) {
  return (
    <section className={styles.section} aria-label={title}>
      <header className={styles.header}>
        <div>
          <h3 className={styles.title}>{title}</h3>
          {description && <p className={styles.description}>{description}</p>}
        </div>
        {actions && <div className={styles.actions}>{actions}</div>}
      </header>
      {children}
    </section>
  )
}
