#!/usr/bin/env bash
set -euo pipefail

# ComicAtlas Linux 按用户安装器。拒绝 root，不调用 sudo。
# 用法：install.sh [--yes] [--no-autostart] [--no-launch]

fail() {
  echo "错误：$*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
用法：install.sh [--yes] [--no-autostart] [--no-launch]

  --yes           非交互安装，自动启动项与启动行为使用默认值（均为是）
  --no-autostart  不创建登录自启项，并移除已有自启项
  --no-launch     安装完成后不启动托盘
  --install-dir <path>  安装到指定绝对路径（默认 ~/.local/opt/comicatlas）
EOF
}

json_escape() {
  local value="$1"
  value="${value//\\/\\\\}"
  value="${value//\"/\\\"}"
  printf '%s' "$value"
}

if [[ "$(id -u)" -eq 0 ]]; then
  fail "不能以 root 运行。请使用普通用户安装；本安装器不会调用 sudo。"
fi

ASSUME_YES=0
WANT_AUTOSTART=''
WANT_LAUNCH=''

INSTALL_DIR=''
while [[ $# -gt 0 ]]; do
  case "$1" in
    --yes|-y)
      ASSUME_YES=1
      shift
      ;;
    --no-autostart)
      WANT_AUTOSTART=0
      shift
      ;;
    --no-launch)
      WANT_LAUNCH=0
      shift
      ;;
    --install-dir)
      [[ $# -ge 2 ]] || fail '--install-dir 需要一个绝对路径'
      INSTALL_DIR="$2"
      shift 2
      ;;
    --install-dir=*)
      INSTALL_DIR="${1#*=}"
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

SOURCE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

[[ -n "${HOME:-}" ]] || fail "HOME 未设置，无法确定用户目录"
if [[ -z "$INSTALL_DIR" ]]; then
  INSTALL_DIR="$HOME/.local/opt/comicatlas"
fi
case "$INSTALL_DIR" in
  /*) ;;
  *) fail "安装目录必须是绝对路径：$INSTALL_DIR" ;;
esac
if [[ "$INSTALL_DIR" == '/' ]]; then
  fail '安装目录不能是 /'
fi
BIN_DIR="$HOME/.local/bin"
CONFIG_ROOT="$INSTALL_DIR"
DATA_ROOT="$INSTALL_DIR/library"
APPLICATIONS_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
AUTOSTART_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/autostart"

for required in comicatlas comicatlas-tray mihon-host.jar cloudstream-host.jar comicatlas.png \
  VERSION build-info.json install.sh uninstall.sh comicatlas.desktop.template; do
  [[ -f "$SOURCE_DIR/$required" ]] || fail "安装包缺少文件：$SOURCE_DIR/$required"
done
for required_dir in tools jre licenses; do
  [[ -d "$SOURCE_DIR/$required_dir" ]] || fail "安装包缺少目录：$SOURCE_DIR/$required_dir"
done

# 仅升级时处理旧托盘：没有旧托盘时（全新安装或保留数据后重装）不停止、不快照、不中止。
OLD_TRAY="$INSTALL_DIR/comicatlas-tray"
OLD_CONFIG="$CONFIG_ROOT/config.json"
if [[ -f "$OLD_TRAY" ]]; then
  echo '==> 检测到旧版本，停止旧托盘'
  if ! "$OLD_TRAY" --stop; then
    echo '警告：旧托盘 --stop 返回非零，继续安装。' >&2
  fi
  if [[ -f "$OLD_CONFIG" ]]; then
    echo '==> 生成升级前 SQLite 快照'
    if ! ( cd "$INSTALL_DIR" && "$OLD_TRAY" --backup-sqlite ); then
      fail '升级前 SQLite 快照失败，安装已中止。数据没有被修改。'
    fi
  fi
else
  echo '==> 未检测到旧托盘，跳过停止与快照'
fi

echo "==> 复制程序文件到 $INSTALL_DIR"
mkdir -p "$INSTALL_DIR"
rm -rf "$INSTALL_DIR/tools" "$INSTALL_DIR/jre" "$INSTALL_DIR/licenses"
mkdir -p "$INSTALL_DIR/tools" "$INSTALL_DIR/jre" "$INSTALL_DIR/licenses"
cp -pR "$SOURCE_DIR/tools/." "$INSTALL_DIR/tools/"
cp -pR "$SOURCE_DIR/jre/." "$INSTALL_DIR/jre/"
cp -pR "$SOURCE_DIR/licenses/." "$INSTALL_DIR/licenses/"
for program in comicatlas comicatlas-tray mihon-host.jar cloudstream-host.jar comicatlas.png \
  VERSION build-info.json uninstall.sh; do
  cp -f "$SOURCE_DIR/$program" "$INSTALL_DIR/$program"
done
chmod 0755 "$INSTALL_DIR/comicatlas" "$INSTALL_DIR/comicatlas-tray" "$INSTALL_DIR/uninstall.sh"
chmod 0755 "$INSTALL_DIR/tools/ffmpeg" "$INSTALL_DIR/tools/ffprobe" \
  "$INSTALL_DIR/tools/cwebp" "$INSTALL_DIR/tools/dwebp" "$INSTALL_DIR/tools/djpeg" \
  "$INSTALL_DIR/jre/bin/java"

echo "==> 创建命令链接 $BIN_DIR/comicatlas"
mkdir -p "$BIN_DIR"
ln -sfn "$INSTALL_DIR/comicatlas-tray" "$BIN_DIR/comicatlas"

echo '==> 写入安装记录'
INSTALL_VERSION="$(cat "$SOURCE_DIR/VERSION")"
mkdir -p "$CONFIG_ROOT"
# install.json 记录安装版本、程序目录和安装时默认数据根；数据根以 config.json 为准。
if ! cat > "$CONFIG_ROOT/install.json" <<EOF
{
  "version": "$(json_escape "$INSTALL_VERSION")",
  "installDir": "$(json_escape "$INSTALL_DIR")",
  "dataRoot": "$(json_escape "$DATA_ROOT")"
}
EOF
then
  echo '警告：写入安装记录失败，安装继续。' >&2
fi

echo '==> 写入桌面项与自启项'
mkdir -p "$APPLICATIONS_DIR"
TEMPLATE_CONTENT="$(cat "$SOURCE_DIR/comicatlas.desktop.template")"
render_desktop() {
  local exec_args="$1" content="$TEMPLATE_CONTENT"
  content="${content//@INSTALL_DIR@/$INSTALL_DIR}"
  content="${content//@EXEC_ARGS@/$exec_args}"
  printf '%s\n' "$content"
}

render_desktop '' > "$APPLICATIONS_DIR/comicatlas.desktop"
chmod 0644 "$APPLICATIONS_DIR/comicatlas.desktop"

if [[ -n "$WANT_AUTOSTART" ]]; then
  AUTOSTART_DECISION="$WANT_AUTOSTART"
elif [[ "$ASSUME_YES" -eq 1 ]]; then
  AUTOSTART_DECISION=1
elif [[ -t 0 ]]; then
  read -r -p '是否登录桌面时自动启动 ComicAtlas？[Y/n] ' answer
  case "$answer" in
    [nN]*) AUTOSTART_DECISION=0 ;;
    *) AUTOSTART_DECISION=1 ;;
  esac
else
  AUTOSTART_DECISION=1
fi

mkdir -p "$AUTOSTART_DIR"
if [[ "$AUTOSTART_DECISION" -eq 1 ]]; then
  render_desktop ' --autostart' > "$AUTOSTART_DIR/comicatlas.desktop"
  printf '%s\n' 'X-GNOME-Autostart-enabled=true' >> "$AUTOSTART_DIR/comicatlas.desktop"
  chmod 0644 "$AUTOSTART_DIR/comicatlas.desktop"
else
  rm -f "$AUTOSTART_DIR/comicatlas.desktop"
fi

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$APPLICATIONS_DIR" >/dev/null 2>&1 || true
fi

if [[ -n "$WANT_LAUNCH" ]]; then
  LAUNCH_DECISION="$WANT_LAUNCH"
elif [[ "$ASSUME_YES" -eq 1 ]]; then
  LAUNCH_DECISION=1
elif [[ -t 0 ]]; then
  read -r -p '是否立即启动 ComicAtlas？[Y/n] ' answer
  case "$answer" in
    [nN]*) LAUNCH_DECISION=0 ;;
    *) LAUNCH_DECISION=1 ;;
  esac
else
  LAUNCH_DECISION=1
fi

if [[ "$LAUNCH_DECISION" -eq 1 ]]; then
  echo '==> 启动 ComicAtlas 托盘'
  ( cd "$INSTALL_DIR" && nohup ./comicatlas-tray >/dev/null 2>&1 & )
fi

echo "安装完成：$INSTALL_DIR"
echo "配置根：$CONFIG_ROOT"
echo "数据根：$DATA_ROOT"
echo "停止托盘：$INSTALL_DIR/comicatlas-tray --stop"
echo "卸载：$INSTALL_DIR/uninstall.sh"
