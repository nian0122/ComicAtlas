export interface RuleDraftCheck {
  payload: string
  error: string
}

/** 规则原文无法解析时保留原文并给出提示，编辑者可以继续修正。 */
export function formatRulePayload(payload: string): { text: string; error: string } {
  try {
    return { text: JSON.stringify(JSON.parse(payload), null, 2), error: '' }
  } catch {
    return { text: payload, error: '规则原文不是有效 JSON' }
  }
}

/** 提交前只做语法与身份检查；规则字段校验以后端为准。 */
export function checkRuleDraft(draft: string, sourceId: string): RuleDraftCheck {
  const payload = draft.trim()
  if (!payload) return { payload: '', error: '规则原文不能为空' }
  let parsed: unknown
  try {
    parsed = JSON.parse(payload)
  } catch {
    return { payload: '', error: '规则原文不是有效 JSON' }
  }
  if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
    return { payload: '', error: '规则原文必须是 JSON 对象' }
  }
  if ((parsed as { id?: unknown }).id !== sourceId) {
    return { payload: '', error: '来源 ID 不能修改' }
  }
  return { payload, error: '' }
}
