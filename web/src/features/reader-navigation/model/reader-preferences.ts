export type ReaderMode = 'strip' | 'single' | 'double'
export type ReaderDirection = 'ltr' | 'rtl'
export type ReaderFit = 'screen' | 'width' | 'height'
export type ReaderQuality = 'lq' | 'hq'

export interface ReaderPreferences {
  mode: ReaderMode
  direction: ReaderDirection
  fit: ReaderFit
  gap: boolean
  quality: ReaderQuality
}

export const READER_PREFERENCES_KEY = 'comicatlas.web.reader.v2'

export const defaultReaderPreferences: ReaderPreferences = {
  mode: 'strip',
  direction: 'ltr',
  fit: 'screen',
  gap: false,
  quality: 'lq',
}

const modes: ReaderMode[] = ['strip', 'single', 'double']
const directions: ReaderDirection[] = ['ltr', 'rtl']
const fits: ReaderFit[] = ['screen', 'width', 'height']
const qualities: ReaderQuality[] = ['lq', 'hq']

interface PreferenceStorage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
}

export function parseReaderPreferences(raw: unknown): ReaderPreferences {
  if (!raw || typeof raw !== 'object') return { ...defaultReaderPreferences }
  const value = raw as Record<string, unknown>
  return {
    mode: modes.includes(value.mode as ReaderMode) ? (value.mode as ReaderMode) : defaultReaderPreferences.mode,
    direction: directions.includes(value.direction as ReaderDirection)
      ? (value.direction as ReaderDirection)
      : defaultReaderPreferences.direction,
    fit: fits.includes(value.fit as ReaderFit) ? (value.fit as ReaderFit) : defaultReaderPreferences.fit,
    gap: typeof value.gap === 'boolean' ? value.gap : defaultReaderPreferences.gap,
    quality: qualities.includes(value.quality as ReaderQuality)
      ? (value.quality as ReaderQuality)
      : defaultReaderPreferences.quality,
  }
}

export function readReaderPreferences(
  storage: PreferenceStorage | undefined = typeof localStorage === 'undefined' ? undefined : localStorage,
): ReaderPreferences {
  if (!storage) return { ...defaultReaderPreferences }
  try {
    const raw = storage.getItem(READER_PREFERENCES_KEY)
    return raw ? parseReaderPreferences(JSON.parse(raw)) : { ...defaultReaderPreferences }
  } catch {
    return { ...defaultReaderPreferences }
  }
}

export function writeReaderPreferences(
  value: ReaderPreferences,
  storage: PreferenceStorage | undefined = typeof localStorage === 'undefined' ? undefined : localStorage,
): void {
  try {
    storage?.setItem(READER_PREFERENCES_KEY, JSON.stringify(value))
  } catch {
    /* 存储不可用时不阻断阅读 */
  }
}
