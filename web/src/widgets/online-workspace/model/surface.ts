export type OnlineSurface = 'management' | 'reader'

export interface OnlineSurfaceConfig {
  routeName: 'online' | 'online-catalog'
  backPrefix: string | string[]
  downloads: boolean
  imports: boolean
  tracking: boolean
  managementLinks: boolean
  browserOpen: boolean
}

export function onlineSurfaceConfig(surface: OnlineSurface): OnlineSurfaceConfig {
  return surface === 'reader'
    ? {
        routeName: 'online-catalog',
        backPrefix: ['/online', '/favorites'],
        downloads: false,
        imports: false,
        tracking: false,
        managementLinks: false,
        browserOpen: false,
      }
    : {
        routeName: 'online',
        backPrefix: ['/manage/online', '/manage/favorites'],
        downloads: true,
        imports: true,
        tracking: true,
        managementLinks: true,
        browserOpen: true,
      }
}
