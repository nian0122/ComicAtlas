#!/usr/bin/env bash
set -euo pipefail

# 获取/构建 Linux 桌面版固定媒体工具与 Temurin 17 JRE。
# Linux 媒体工具直接复用 go/Dockerfile 的 tools-build / image-tools-build 阶段，
# 不修改 Dockerfile；JRE 按 tools.lock.json 的固定 URL 下载并校验 SHA-256。

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# 脚本位于 scripts/release/desktop，向上三级即发布仓库根目录。
RELEASE_ROOT="$(cd -- "$SCRIPT_DIR/../../.." && pwd)"

LOCK_FILE="$SCRIPT_DIR/tools.lock.json"
TOOLS_DIR="$RELEASE_ROOT/dist/desktop/tools"
JRE_DIR="$RELEASE_ROOT/dist/desktop/jre"
CACHE_DIR="$RELEASE_ROOT/dist/desktop/.cache"
SKIP_TOOLS=0
SKIP_JRE=0

fail() {
  echo "错误：$*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
用法：fetch-tools.sh [选项]

  --tools-dir DIR   媒体工具输出目录（默认 dist/desktop/tools）
  --jre-dir DIR     Temurin 17 JRE 输出目录（默认 dist/desktop/jre）
  --lock FILE       锁文件路径（默认 scripts/release/desktop/tools.lock.json）
  --cache-dir DIR   下载缓存目录（默认 dist/desktop/.cache）
  --skip-tools      只获取 JRE
  --skip-jre        只获取媒体工具
  -h, --help        显示本帮助

媒体工具复用 go/Dockerfile 的 tools-build 与 image-tools-build 阶段，
需要本机可用的 Docker；JRE 从 Eclipse Adoptium 固定发行包下载并校验 SHA-256。
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --tools-dir)
      [[ $# -ge 2 ]] || fail "--tools-dir 需要参数"
      TOOLS_DIR="$2"
      shift 2
      ;;
    --jre-dir)
      [[ $# -ge 2 ]] || fail "--jre-dir 需要参数"
      JRE_DIR="$2"
      shift 2
      ;;
    --lock)
      [[ $# -ge 2 ]] || fail "--lock 需要参数"
      LOCK_FILE="$2"
      shift 2
      ;;
    --cache-dir)
      [[ $# -ge 2 ]] || fail "--cache-dir 需要参数"
      CACHE_DIR="$2"
      shift 2
      ;;
    --skip-tools)
      SKIP_TOOLS=1
      shift
      ;;
    --skip-jre)
      SKIP_JRE=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      fail "未知参数：$1"
      ;;
  esac
done

[[ -f "$LOCK_FILE" ]] || fail "找不到锁文件：$LOCK_FILE"

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || fail "找不到 $1，请确认已在 PATH 中"
}

require_cmd python3
require_cmd sha256sum
require_cmd tar

absolute_dir() {
  local path="$1"
  mkdir -p "$path"
  (cd -- "$path" && pwd)
}

TOOLS_DIR="$(absolute_dir "$TOOLS_DIR")"
JRE_DIR="$(absolute_dir "$JRE_DIR")"
mkdir -p "$CACHE_DIR"
CACHE_DIR="$(cd -- "$CACHE_DIR" && pwd)"

# 从锁文件读取点分路径的值；只用于提取标量，避免引入 jq 依赖。
lock_get() {
  python3 - "$LOCK_FILE" "$1" <<'PY'
import json
import sys

path = sys.argv[2].split('.')
with open(sys.argv[1], encoding='utf-8') as handle:
    value = json.load(handle)
for key in path:
    if isinstance(value, list):
        value = value[int(key)]
    else:
        value = value[key]
if isinstance(value, (dict, list)):
    print(json.dumps(value, ensure_ascii=False))
else:
    print(value)
PY
}

download() {
  local url="$1" dest="$2"
  if [[ -f "$dest" ]]; then
    echo "复用已下载：$dest"
    return 0
  fi
  mkdir -p "$(dirname -- "$dest")"
  echo "下载 $url"
  if command -v curl >/dev/null 2>&1; then
    curl -fL --retry 5 --retry-delay 2 --retry-all-errors -o "$dest.part" "$url"
  elif command -v wget >/dev/null 2>&1; then
    wget -O "$dest.part" "$url"
  else
    fail "找不到 curl 或 wget，无法下载 $url"
  fi
  mv -f "$dest.part" "$dest"
}

verify_sha256() {
  local file="$1" expected="$2" label="$3" actual
  actual="$(sha256sum "$file" | awk '{print $1}')"
  if [[ "$actual" != "$expected" ]]; then
    fail "$label SHA-256 校验失败：期望 $expected，实际 $actual"
  fi
  echo "✓ $label SHA-256 通过"
}

first_line() {
  printf '%s' "${1%%$'\n'*}"
}

show_version() {
  local exe="$1" label="$2" out
  out="$("$exe" -version 2>&1 || true)"
  printf '%s: %s\n' "$label" "$(first_line "$out")"
}

jre_is_current() {
  local java_bin="$1" release_file="$2" implementor="$3" os_name="$4"
  [[ -x "$java_bin" ]] || return 1
  [[ -f "$release_file" ]] || return 1
  grep -q "IMPLEMENTOR_VERSION=\"$implementor\"" "$release_file" || return 1
  grep -q "OS_NAME=\"$os_name\"" "$release_file" || return 1
  return 0
}

fetch_jre() {
  local url sha version archive os_name implementor target out
  url="$(lock_get linux.jre.url)"
  sha="$(lock_get linux.jre.sha256)"
  version="$(lock_get linux.jre.version)"
  archive="$(lock_get linux.jre.archiveType)"
  os_name="$(lock_get linux.jre.osName)"
  implementor="$(lock_get linux.jre.implementorVersion)"
  target="$CACHE_DIR/jre-linux-$version.$archive"

  if jre_is_current "$JRE_DIR/bin/java" "$JRE_DIR/release" "$implementor" "$os_name"; then
    echo "Linux JRE 已存在且版本匹配（$version），跳过下载。"
  else
    download "$url" "$target"
    verify_sha256 "$target" "$sha" "Temurin Linux JRE $version"
    rm -rf "$JRE_DIR"
    mkdir -p "$JRE_DIR"
    tar -xzf "$target" -C "$JRE_DIR" --strip-components=1
  fi

  [[ -x "$JRE_DIR/bin/java" ]] || fail "Linux JRE 缺少 bin/java：$JRE_DIR"
  out="$("$JRE_DIR/bin/java" -version 2>&1)"
  printf '%s\n' "$out"
  printf '%s\n' "$out" | grep -q "$version" || fail "Linux JRE java -version 未报告 $version"
  echo "✓ Linux JRE $version 可执行"
}

tool_version_matches() {
  local exe="$1" expected="$2" out
  [[ -x "$exe" ]] || return 1
  out="$("$exe" -version 2>&1 || true)"
  printf '%s\n' "$out" | grep -q -- "$expected"
}

tools_are_current() {
  local ffmpeg_ver="$1" webp_ver="$2" jpeg_ver="$3"
  tool_version_matches "$TOOLS_DIR/ffmpeg" "$ffmpeg_ver" \
    && tool_version_matches "$TOOLS_DIR/ffprobe" "$ffmpeg_ver" \
    && tool_version_matches "$TOOLS_DIR/cwebp" "$webp_ver" \
    && tool_version_matches "$TOOLS_DIR/dwebp" "$webp_ver" \
    && tool_version_matches "$TOOLS_DIR/djpeg" "$jpeg_ver"
}

copy_from_image() {
  local image="$1" src="$2" dest="$3" cid
  cid="$(docker create "$image")" || fail "无法从镜像创建容器：$image"
  if ! docker cp "$cid:$src" "$dest"; then
    docker rm -f "$cid" >/dev/null 2>&1 || true
    fail "无法从 $image 复制 $src"
  fi
  docker rm -f "$cid" >/dev/null 2>&1 || true
}

fetch_linux_tools() {
  local strategy ffmpeg_ver webp_ver jpeg_ver
  strategy="$(lock_get linux.mediaTools.strategy)"
  [[ "$strategy" == "go-dockerfile" ]] || fail "不支持的 Linux 媒体工具策略：$strategy"

  ffmpeg_ver="$(lock_get mediaToolSources.ffmpeg.version)"
  webp_ver="$(lock_get mediaToolSources.libwebp.version)"
  jpeg_ver="$(lock_get mediaToolSources.libjpegTurbo.version)"

  if tools_are_current "$ffmpeg_ver" "$webp_ver" "$jpeg_ver"; then
    echo "Linux 媒体工具已存在且版本匹配（FFmpeg $ffmpeg_ver / WebP $webp_ver / libjpeg-turbo $jpeg_ver），跳过 Docker 构建。"
  else
    require_cmd docker
    local dockerfile context media_stage image_stage media_tag image_tag
    dockerfile="$(lock_get linux.mediaTools.dockerfile)"
    context="$(lock_get linux.mediaTools.context)"
    media_stage="$(lock_get linux.mediaTools.stages.media)"
    image_stage="$(lock_get linux.mediaTools.stages.image)"
    media_tag="comicatlas-desktop-media-tools:local"
    image_tag="comicatlas-desktop-image-tools:local"

    echo "==> 构建 Linux 媒体工具（$media_stage）"
    docker build --file "$RELEASE_ROOT/$dockerfile" --target "$media_stage" -t "$media_tag" "$RELEASE_ROOT/$context"
    echo "==> 构建 Linux 图像工具（$image_stage）"
    docker build --file "$RELEASE_ROOT/$dockerfile" --target "$image_stage" -t "$image_tag" "$RELEASE_ROOT/$context"

    mkdir -p "$TOOLS_DIR"
    copy_from_image "$media_tag" "/opt/media-tools/bin/ffmpeg" "$TOOLS_DIR/ffmpeg"
    copy_from_image "$media_tag" "/opt/media-tools/bin/ffprobe" "$TOOLS_DIR/ffprobe"
    copy_from_image "$image_tag" "/opt/image-tools/bin/cwebp" "$TOOLS_DIR/cwebp"
    copy_from_image "$image_tag" "/opt/image-tools/bin/dwebp" "$TOOLS_DIR/dwebp"
    copy_from_image "$image_tag" "/opt/image-tools/bin/djpeg" "$TOOLS_DIR/djpeg"
    chmod 0755 "$TOOLS_DIR/ffmpeg" "$TOOLS_DIR/ffprobe" "$TOOLS_DIR/cwebp" "$TOOLS_DIR/dwebp" "$TOOLS_DIR/djpeg"

    tools_are_current "$ffmpeg_ver" "$webp_ver" "$jpeg_ver" || fail "构建后的 Linux 媒体工具版本校验失败。"
  fi

  echo "==> 校验 Linux 媒体工具"
  show_version "$TOOLS_DIR/ffmpeg" ffmpeg
  show_version "$TOOLS_DIR/ffprobe" ffprobe
  show_version "$TOOLS_DIR/cwebp" cwebp
  show_version "$TOOLS_DIR/dwebp" dwebp
  show_version "$TOOLS_DIR/djpeg" djpeg
}

echo "锁文件：$LOCK_FILE"
if [[ "$SKIP_JRE" -eq 0 ]]; then
  echo "==> 获取 Linux Temurin 17 JRE"
  fetch_jre
fi
if [[ "$SKIP_TOOLS" -eq 0 ]]; then
  echo "==> 获取 Linux 媒体工具"
  fetch_linux_tools
fi
if [[ "$SKIP_JRE" -eq 1 && "$SKIP_TOOLS" -eq 1 ]]; then
  echo "已跳过 JRE 与媒体工具。"
fi
echo "完成："
echo "  tools: $TOOLS_DIR"
echo "  jre:   $JRE_DIR"
