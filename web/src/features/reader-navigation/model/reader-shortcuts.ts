import type { ReaderDirection } from './reader-preferences'

export type ReaderCommand =
  | 'toggle-chrome'
  | 'previous-page'
  | 'next-page'
  | 'previous-chapter'
  | 'next-chapter'
  | 'first-page'
  | 'last-page'
  | 'fullscreen'
  | 'catalog'
  | 'mark'
  | 'upgrade'

export interface ReaderKey {
  key: string
  code?: string
  shiftKey?: boolean
  ctrlKey?: boolean
  metaKey?: boolean
  altKey?: boolean
}

export function readerCommand(input: ReaderKey, direction: ReaderDirection): ReaderCommand | null {
  if (input.ctrlKey || input.metaKey || input.altKey) return null
  if (input.shiftKey && input.key === 'ArrowLeft') return 'previous-chapter'
  if (input.shiftKey && input.key === 'ArrowRight') return 'next-chapter'
  if (input.key === ' ' || input.key === 'Spacebar' || input.code === 'Space') return 'toggle-chrome'
  if (input.key === 'Home') return 'first-page'
  if (input.key === 'End') return 'last-page'
  if (input.key.toLowerCase() === 'f') return 'fullscreen'
  if (input.key.toLowerCase() === 'c') return 'catalog'
  if (input.key.toLowerCase() === 'm') return 'mark'
  if (input.key.toLowerCase() === 'h') return 'upgrade'
  if (input.key === 'ArrowLeft') return direction === 'rtl' ? 'next-page' : 'previous-page'
  if (input.key === 'ArrowRight') return direction === 'rtl' ? 'previous-page' : 'next-page'
  return null
}
