/** 视频错误文案：阅读器与短视频共用同一套可行动提示，避免各写一份。 */
const CODEC_MESSAGE = '当前浏览器无法播放此视频，可在管理端转为 H.264／MP4 后重试'
const NETWORK_MESSAGE = '视频加载失败，请检查连接后重试'
const GENERIC_MESSAGE = '视频无法播放，请重试'

export function videoErrorMessage(error?: MediaError | null): string {
  if (!error) return GENERIC_MESSAGE
  if (error.code === 3 || error.code === 4) return CODEC_MESSAGE
  if (error.code === 2) return NETWORK_MESSAGE
  return GENERIC_MESSAGE
}
