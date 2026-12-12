import styles from './stats-card.module.css'

interface StatsCardProps {
  title: string
  value: number | string
  description?: string
  valueColor?: string
  // colours the value as a gain (red) or a loss (green), Taiwan convention
  tone?: 'up' | 'down'
}

export default function StatsCard({ title, value, description, valueColor, tone }: StatsCardProps) {
  return (
    <div className={styles.card}>
      <div className={styles.title}>{title}</div>
      <div
        className={`${styles.value} ${tone ? styles[tone] : ''}`}
        style={valueColor ? { color: valueColor } : undefined}
      >
        {value}
      </div>
      {description && <div className={styles.description}>{description}</div>}
    </div>
  )
}
