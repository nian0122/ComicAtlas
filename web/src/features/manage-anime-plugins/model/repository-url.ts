export const MAX_REPOSITORY_URL_LENGTH = 2048

/** 与后端仓库地址契约对齐：HTTPS、主机名合法，且不含凭据、查询参数与片段。 */
function isValidRepositoryHostname(hostname: string) {
  if (!hostname || hostname.length > 253) return false
  if (hostname.startsWith('[') && hostname.endsWith(']')) return hostname.includes(':')
  const labels = hostname.replace(/\.$/, '').split('.')
  return labels.every(
    (label) => label.length > 0 && label.length <= 63 && /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i.test(label),
  )
}

/** 返回空字符串表示通过；调用方应先去除地址首尾空白。 */
export function validateRepositoryUrl(value: string) {
  if (!value) return '请输入动漫插件仓库地址'
  if (value.length > MAX_REPOSITORY_URL_LENGTH) return `动漫插件仓库地址不能超过 ${MAX_REPOSITORY_URL_LENGTH} 个字符`
  if (!/^https:\/\//i.test(value)) return '动漫插件仓库地址必须使用 HTTPS'
  const authority = /^https:\/\/([^/?#]+)/i.exec(value)?.[1] ?? ''
  if (!authority) return '动漫插件仓库地址必须包含有效的主机名'
  let parsed: URL
  try {
    parsed = new URL(value)
  } catch {
    return '请输入有效的 HTTPS 仓库地址'
  }
  if (parsed.protocol !== 'https:') return '动漫插件仓库地址必须使用 HTTPS'
  if (authority.includes('@') || parsed.username || parsed.password) return '动漫插件仓库地址不能包含用户名或密码'
  if (value.includes('?') || parsed.search) return '动漫插件仓库地址不能包含查询参数'
  if (value.includes('#') || parsed.hash) return '动漫插件仓库地址不能包含片段'
  if (!isValidRepositoryHostname(parsed.hostname)) return '动漫插件仓库地址必须包含有效的主机名'
  return ''
}
