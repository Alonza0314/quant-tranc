import type { ReactNode } from 'react'
import styles from './modal.module.css'
import Button from '../button/button'

interface ModalProps {
  isOpen: boolean
  onClose: () => void
  title: string
  children: ReactNode
  onSubmit?: () => void
  submitLabel?: string
  submitDisabled?: boolean
  // extra buttons, shown between Cancel and the submit button
  actions?: ReactNode
}

export default function Modal({ 
  isOpen, 
  onClose, 
  title, 
  children,
  onSubmit,
  submitLabel = '確定',
  submitDisabled = false,
  actions,
}: ModalProps) {
  if (!isOpen) return null

  return (
    <div className={styles.overlay}>
      <div className={styles.modal} role="dialog" aria-modal="true" aria-label={title}>
        <div className={styles.header}>
          <h2 className={styles.title}>{title}</h2>
        </div>
        <div className={styles.body}>
          {children}
        </div>
        <div className={styles.footer}>
          <Button variant="secondary" onClick={onClose}>
            取消
          </Button>
          {actions}
          {onSubmit && (
            <Button onClick={onSubmit} disabled={submitDisabled}>
              {submitLabel}
            </Button>
          )}
        </div>
      </div>
    </div>
  )
}
