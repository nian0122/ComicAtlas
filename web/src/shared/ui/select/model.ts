export type AppSelectValue = string | number | boolean | null

export interface AppSelectOption {
  value: AppSelectValue
  label: string
  disabled?: boolean
}
