#!/usr/bin/env bash
set -euo pipefail

# ComicAtlas Linux 按用户卸载器。默认保留配置根与数据根。
# 用法：uninstall.sh [--yes] [--delete-data]

fail() {
  echo "错误：$*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
用法：uninstall.sh [--yes] [--delete-data]

  --yes          非交互卸载；默认保留配置和数据
  --delete-data  显式删除配置根和数据根；交互模式下仍会二次确认
EOF
}

if [[ "$(id -u)" -eq 0 ]]; then
  fail "不能以 root 运行。请使用普通用户卸载；本卸载器不会调用 sudo。"
fi

ASSUME_YES=0
DELETE_DATA=0

for arg in "$@"; do
  case "$arg" in
    --yes|-y)
      ASSUME_YES=1
      ;;
    --delete-data)
      DELETE_DATA=1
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

[[ -n "${HOME:-}" ]] || fail "HOME 未设置，无法确定用户目录"
INSTALL_DIR="$HOME/.local/opt/comicatlas"
BIN_DIR="$HOME/.local/bin"
DATA_ROOT="${XDG_DATA_HOME:-$HOME/.local/share}/comicatlas"
CONFIG_ROOT="${XDG_CONFIG_HOME:-$HOME/.config}/comicatlas"
APPLICATIONS_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
AUTOSTART_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/autostart"

TRAY="$INSTALL_DIR/comicatlas-tray"
if [[ -x "$TRAY" ]]; then
  echo '==> 停止 ComicAtlas 托盘'
  if ! "$TRAY" --stop; then
    echo '警告：托盘 --stop 返回非零，继续卸载。' >&2
  fi
else
  echo '==> 未找到托盘可执行文件，跳过停止'
fi

echo '==> 移除命令链接、桌面项、自启项与程序目录'
if [[ -L "$BIN_DIR/comicatlas" ]]; then
  rm -f -- "$BIN_DIR/comicatlas"
elif [[ -e "$BIN_DIR/comicatlas" ]]; then
  echo "警告：$BIN_DIR/comicatlas 不是符号链接，保留不动。" >&2
fi
rm -f -- "$APPLICATIONS_DIR/comicatlas.desktop"
rm -f -- "$AUTOSTART_DIR/comicatlas.desktop"
rm -rf -- "$INSTALL_DIR"

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$APPLICATIONS_DIR" >/dev/null 2>&1 || true
fi

DELETE_DECISION=0
if [[ "$DELETE_DATA" -eq 1 ]]; then
  DELETE_DECISION=1
  if [[ "$ASSUME_YES" -eq 0 && -t 0 ]]; then
    read -r -p "删除后无法恢复，确认删除 $CONFIG_ROOT 和 $DATA_ROOT？[y/N] " answer
    case "$answer" in
      [yY]*) DELETE_DECISION=1 ;;
      *) DELETE_DECISION=0 ;;
    esac
  fi
elif [[ "$ASSUME_YES" -eq 1 ]]; then
  DELETE_DECISION=0
elif [[ -t 0 ]]; then
  read -r -p '是否保留 ComicAtlas 配置和数据？[Y/n] ' answer
  case "$answer" in
    [nN]*)
      read -r -p "删除后无法恢复，确认删除 $CONFIG_ROOT 和 $DATA_ROOT？[y/N] " confirm
      case "$confirm" in
        [yY]*) DELETE_DECISION=1 ;;
        *) DELETE_DECISION=0 ;;
      esac
      ;;
    *)
      DELETE_DECISION=0
      ;;
  esac
fi

if [[ "$DELETE_DECISION" -eq 1 ]]; then
  remove_tree() {
    local path="$1"
    [[ -n "$path" && "$path" != '/' ]] || fail "拒绝删除非法路径：$path"
    rm -rf -- "$path"
  }
  echo "==> 删除配置根与数据根"
  echo "    $CONFIG_ROOT"
  echo "    $DATA_ROOT"
  remove_tree "$CONFIG_ROOT"
  remove_tree "$DATA_ROOT"
  echo '配置和数据已删除。'
else
  echo "未删除配置根：$CONFIG_ROOT"
  echo "未删除数据根：$DATA_ROOT"
fi

echo '卸载完成。'
