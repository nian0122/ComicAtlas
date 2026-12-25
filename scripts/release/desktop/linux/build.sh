#!/usr/bin/env bash
set -euo pipefail

# 组装 Linux 桌面安装包：暂存程序文件、生成 .tar.gz 与 makeself .run。
# 用法：build.sh <version> <toolsDir> <jreDir> <mihonJar> <cloudstreamJar> [--skip-build]

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# 脚本位于 scripts/release/desktop/linux，向上四级即发布仓库根目录。
RELEASE_ROOT="$(cd -- "$SCRIPT_DIR/../../../.." && pwd)"

STAGING_DIR="$RELEASE_ROOT/dist/desktop/linux/ComicAtlas"
OUTPUT_DIR="$RELEASE_ROOT/dist/desktop/linux"
TEMPLATE_PATH="$SCRIPT_DIR/comicatlas.desktop.template"
INSTALL_PATH="$SCRIPT_DIR/install.sh"
UNINSTALL_PATH="$SCRIPT_DIR/uninstall.sh"
ICON_PATH="$RELEASE_ROOT/go/cmd/desktop-tray/assets/icon.png"
ROOT_LICENSE="$RELEASE_ROOT/LICENSE"
MIHON_LICENSE_DIR="$RELEASE_ROOT/go/services/mihon-host/licenses"
CLOUDSTREAM_LICENSE_DIR="$RELEASE_ROOT/go/services/cloudstream-host"
LINUX_LICENSE_DIR="$SCRIPT_DIR/licenses"
TOOLS_FILES=(ffmpeg ffprobe cwebp dwebp djpeg)
CLOUDSTREAM_LICENSE_FILES=(
  LICENSE
  THIRD_PARTY_NOTICES.md
  TRADEMARK.md
  third_party/UPSTREAM.md
  third_party/cloudstream/LICENSE
  third_party/nicehttp/LICENSE
)

fail() {
  echo "错误：$*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
用法：build.sh <version> <toolsDir> <jreDir> <mihonJar> <cloudstreamJar> [--skip-build]

  version      发布版本号，例如 0.1.0
  toolsDir     Linux 媒体工具目录（ffmpeg/ffprobe/cwebp/dwebp/djpeg）
  jreDir       Temurin 21 JRE 目录（需包含 bin/java）
  mihonJar     mihon-host-all.jar
  cloudstreamJar  cloudstream-host-all.jar
  --skip-build 仅打包，复用已构建的 go/comicatlas 与
               go/cmd/desktop-tray/comicatlas-tray；完整 CI 必须执行真实构建

输出：
  dist/desktop/linux/ComicAtlas-<version>-linux-x64.tar.gz
  dist/desktop/linux/ComicAtlas-<version>-linux-x64.run
EOF
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  usage
  exit 0
fi

if [[ $# -lt 5 ]]; then
  usage >&2
  exit 2
fi

VERSION="$1"
TOOLS_DIR="$2"
JRE_DIR="$3"
MIHON_JAR="$4"
CLOUDSTREAM_JAR="$5"
shift 5

SKIP_BUILD=0
for arg in "$@"; do
  case "$arg" in
    --skip-build)
      SKIP_BUILD=1
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      fail "未知参数：$arg"
      ;;
  esac
done

if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+([-.+][0-9A-Za-z.+-]+)?$ ]]; then
  fail "版本号格式无效：$VERSION（示例：0.1.0）"
fi

resolve_dir() {
  local path="$1" label="$2"
  [[ -n "$path" ]] || fail "必须提供 $label"
  [[ -d "$path" ]] || fail "$label 不存在或不是目录：$path"
  (cd -- "$path" && pwd)
}

resolve_file() {
  local path="$1" label="$2"
  [[ -n "$path" ]] || fail "必须提供 $label"
  [[ -f "$path" ]] || fail "$label 不存在或不是文件：$path"
  (cd -- "$(dirname -- "$path")" && printf '%s/%s\n' "$PWD" "$(basename -- "$path")")
}

TOOLS_DIR="$(resolve_dir "$TOOLS_DIR" '工具目录 <toolsDir>')"
JRE_DIR="$(resolve_dir "$JRE_DIR" 'JRE 目录 <jreDir>')"
MIHON_JAR="$(resolve_file "$MIHON_JAR" 'Mihon 宿主 <mihonJar>')"
CLOUDSTREAM_JAR="$(resolve_file "$CLOUDSTREAM_JAR" 'CloudStream 宿主 <cloudstreamJar>')"

for tool in "${TOOLS_FILES[@]}"; do
  [[ -f "$TOOLS_DIR/$tool" ]] || fail "工具目录缺少 $tool：$TOOLS_DIR"
done
[[ -f "$JRE_DIR/bin/java" ]] || fail "JRE 目录缺少 bin/java：$JRE_DIR"
[[ -f "$ICON_PATH" ]] || fail "缺少托盘图标：$ICON_PATH"
[[ -f "$ROOT_LICENSE" ]] || fail "缺少仓库许可证文件：$ROOT_LICENSE"
[[ -d "$MIHON_LICENSE_DIR" ]] || fail "缺少 Mihon 许可目录：$MIHON_LICENSE_DIR"
[[ -d "$CLOUDSTREAM_LICENSE_DIR" ]] || fail "缺少 CloudStream 许可目录：$CLOUDSTREAM_LICENSE_DIR"
for license_file in "${CLOUDSTREAM_LICENSE_FILES[@]}"; do
  [[ -f "$CLOUDSTREAM_LICENSE_DIR/$license_file" ]] || fail "缺少 CloudStream 许可文件：$CLOUDSTREAM_LICENSE_DIR/$license_file"
done
[[ -f "$LINUX_LICENSE_DIR/README.md" ]] || fail "缺少 Linux 许可说明：$LINUX_LICENSE_DIR/README.md"
[[ -f "$TEMPLATE_PATH" ]] || fail "缺少桌面项模板：$TEMPLATE_PATH"
[[ -f "$INSTALL_PATH" ]] || fail "缺少安装脚本：$INSTALL_PATH"
[[ -f "$UNINSTALL_PATH" ]] || fail "缺少卸载脚本：$UNINSTALL_PATH"
[[ -f "$RELEASE_ROOT/web/dist/index.html" ]] || fail "缺少已构建的前端资源：$RELEASE_ROOT/web/dist/index.html（请先运行 Task 9 的前端构建）"

for command in go git tar makeself python3; do
  command -v "$command" >/dev/null 2>&1 || fail "找不到 $command，请确认已在 PATH 中"
done

json_escape() {
  local value="$1"
  value="${value//\\/\\\\}"
  value="${value//\"/\\\"}"
  printf '%s' "$value"
}

# 清理旧的暂存目录，避免上一次构建的残留文件混入安装包。
rm -rf "$STAGING_DIR"
mkdir -p "$STAGING_DIR" "$OUTPUT_DIR"

echo '==> 准备前端资源（build-assets.sh --skip-build）'
(
  cd "$RELEASE_ROOT"
  bash scripts/release/desktop/build-assets.sh --skip-build
) || fail "前端资源准备失败：scripts/release/desktop/build-assets.sh 返回非零退出码"

if [[ "$SKIP_BUILD" -eq 0 ]]; then
  echo '==> 构建桌面后端 comicatlas'
  (
    cd "$RELEASE_ROOT/go"
    CGO_ENABLED=1 go build -tags desktop -trimpath -ldflags '-s -w' -o "$STAGING_DIR/comicatlas" ./cmd/comicatlas
  ) || fail "后端构建失败：go build ./cmd/comicatlas 返回非零退出码"

  echo '==> 构建托盘 comicatlas-tray'
  (
    cd "$RELEASE_ROOT/go/cmd/desktop-tray"
    CGO_ENABLED=1 go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$STAGING_DIR/comicatlas-tray" .
  ) || fail "托盘构建失败：go build ./cmd/desktop-tray 返回非零退出码"
else
  echo '==> 复用已构建的二进制（--skip-build）'
  PRECOMPILED_BACKEND="$RELEASE_ROOT/go/comicatlas"
  PRECOMPILED_TRAY="$RELEASE_ROOT/go/cmd/desktop-tray/comicatlas-tray"
  [[ -f "$PRECOMPILED_BACKEND" ]] || fail "--skip-build 需要预先构建 $PRECOMPILED_BACKEND"
  [[ -f "$PRECOMPILED_TRAY" ]] || fail "--skip-build 需要预先构建 $PRECOMPILED_TRAY"
  cp -f "$PRECOMPILED_BACKEND" "$STAGING_DIR/comicatlas"
  cp -f "$PRECOMPILED_TRAY" "$STAGING_DIR/comicatlas-tray"
fi

[[ -f "$STAGING_DIR/comicatlas" ]] || fail "未生成后端二进制：$STAGING_DIR/comicatlas"
[[ -f "$STAGING_DIR/comicatlas-tray" ]] || fail "未生成托盘二进制：$STAGING_DIR/comicatlas-tray"

echo '==> 暂存 tools/ 与 jre/'
mkdir -p "$STAGING_DIR/tools" "$STAGING_DIR/jre"
cp -R "$TOOLS_DIR/." "$STAGING_DIR/tools/"
cp -R "$JRE_DIR/." "$STAGING_DIR/jre/"

echo '==> 暂存 Mihon 宿主、CloudStream 宿主、图标、许可与安装脚本'
cp -f "$MIHON_JAR" "$STAGING_DIR/mihon-host.jar"
cp -f "$CLOUDSTREAM_JAR" "$STAGING_DIR/cloudstream-host.jar"
cp -f "$ICON_PATH" "$STAGING_DIR/comicatlas.png"
cp -f "$TEMPLATE_PATH" "$STAGING_DIR/comicatlas.desktop.template"
cp -f "$INSTALL_PATH" "$STAGING_DIR/install.sh"
cp -f "$UNINSTALL_PATH" "$STAGING_DIR/uninstall.sh"

mkdir -p "$STAGING_DIR/licenses/mihon-host"
cp -f "$ROOT_LICENSE" "$STAGING_DIR/licenses/LICENSE"
cp -R "$MIHON_LICENSE_DIR/." "$STAGING_DIR/licenses/mihon-host/"
for license_file in "${CLOUDSTREAM_LICENSE_FILES[@]}"; do
  license_target="$STAGING_DIR/licenses/cloudstream-host/$license_file"
  mkdir -p "$(dirname -- "$license_target")"
  cp -f "$CLOUDSTREAM_LICENSE_DIR/$license_file" "$license_target"
done
cp -R "$LINUX_LICENSE_DIR/." "$STAGING_DIR/licenses/"

echo '==> 写入 VERSION 与 build-info.json'
printf '%s' "$VERSION" > "$STAGING_DIR/VERSION"

if ! RELEASE_COMMIT="$(git -C "$RELEASE_ROOT" rev-parse HEAD)"; then
  fail "无法读取发布仓库提交：git rev-parse HEAD 失败"
fi
BUILT_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

tools_files_json=''
for tool in "${TOOLS_FILES[@]}"; do
  if [[ -n "$tools_files_json" ]]; then
    tools_files_json+=', '
  fi
  tools_files_json+="\"$tool\""
done

JRE_NAME="$(basename -- "$JRE_DIR")"
MIHON_NAME="$(basename -- "$MIHON_JAR")"
CLOUDSTREAM_NAME="$(basename -- "$CLOUDSTREAM_JAR")"
cat > "$STAGING_DIR/build-info.json" <<EOF
{
  "version": "$(json_escape "$VERSION")",
  "builtAt": "$(json_escape "$BUILT_AT")",
  "releaseCommit": "$(json_escape "$RELEASE_COMMIT")",
  "tools": {
    "source": "$(json_escape "$TOOLS_DIR")",
    "files": [ $tools_files_json ]
  },
  "jre": {
    "source": "$(json_escape "$JRE_DIR")",
    "name": "$(json_escape "$JRE_NAME")"
  },
  "mihonHost": {
    "source": "$(json_escape "$MIHON_JAR")",
    "name": "$(json_escape "$MIHON_NAME")"
  },
  "cloudStreamHost": {
    "source": "$(json_escape "$CLOUDSTREAM_JAR")",
    "name": "$(json_escape "$CLOUDSTREAM_NAME")"
  }
}
EOF

chmod 0755 "$STAGING_DIR/comicatlas" "$STAGING_DIR/comicatlas-tray" \
  "$STAGING_DIR/install.sh" "$STAGING_DIR/uninstall.sh"

TARBALL="$OUTPUT_DIR/ComicAtlas-$VERSION-linux-x64.tar.gz"
RUNFILE="$OUTPUT_DIR/ComicAtlas-$VERSION-linux-x64.run"

echo "==> 生成 $TARBALL"
rm -f "$TARBALL"
tar -czf "$TARBALL" -C "$OUTPUT_DIR" 'ComicAtlas'

echo "==> 生成 $RUNFILE"
rm -f "$RUNFILE"
makeself --gzip "$STAGING_DIR" "$RUNFILE" "ComicAtlas $VERSION" ./install.sh

# makeself 2.4.5（ubuntu-22.04）会拒绝未知参数；把未知参数直接转发给
# install.sh，使 `./ComicAtlas-<version>-linux-x64.run --yes --no-launch` 可用。
# 替换块保持原来的 5 行，避免改变头部 skip 行数。
echo '==> 允许 .run 转发安装参数'
python3 - "$RUNFILE" <<'PY'
import sys

path = sys.argv[1]
with open(path, 'rb') as handle:
    data = handle.read()
old = b'    -*)\n\techo Unrecognized flag : "$1" >&2\n\tMS_Help\n\texit 1\n\t;;'
new = b'    -*)\n\tbreak\n\t# forward installer flags\n\t#\n\t;;'
if old not in data:
    raise SystemExit('无法在 makeself 头部找到未知参数处理块')
with open(path, 'wb') as handle:
    handle.write(data.replace(old, new, 1))
PY

chmod 0755 "$RUNFILE"

[[ -f "$TARBALL" ]] || fail "未生成 tar 包：$TARBALL"
[[ -x "$RUNFILE" ]] || fail "未生成可执行 .run：$RUNFILE"

echo "完成："
echo "  $TARBALL"
echo "  $RUNFILE"
