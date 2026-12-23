import crypto from 'node:crypto';

function wrapBase64(buf, width = 76) {
  const b64 = buf.toString('base64');
  const lines = [];
  for (let i = 0; i < b64.length; i += width) {
    lines.push(b64.slice(i, i + width));
  }
  return lines.join('\n');
}

function sha256(buf) {
  return crypto.createHash('sha256').update(buf).digest('hex');
}

/**
 * Generate a single-step offline panel upgrade script that recognizes
 * ALL historical known panel hashes (original 202408160739/R1, 20261222,
 * 20261222.1, etc.) and atomically updates both index.html.gz and
 * Initialization.js.gz with verified backup & rollback.
 */
export function generatePanelScript({
  version,
  indexGz,
  initJsGz,
  knownPanelHashes,
  knownInitJsHashes,
}) {
  const newIndexHash = sha256(indexGz);
  const newInitHash = sha256(initJsGz);

  const panelCases = knownPanelHashes
    .map((item) => `  "${item.sha256}") echo '${item.label}'; panel_known=1 ;;`)
    .join('\n');

  const knownPanelList = knownPanelHashes.map((item) => item.sha256).join('|');
  const knownInitList = knownInitJsHashes.map((item) => item.sha256).join('|');

  const safeVer = version.replace(/[^A-Za-z0-9._-]/g, '_');

  return `#!/system/bin/sh
# SFM ${version} | Single-step offline panel update (supports 202408160739 / R1 / 20261222 / 20261222.1 / prior releases).
# Usage: /system/bin/sh SFM-${version}.sh [check|install|restore]
# The embedded base64 payloads are gzip-compressed index.html and Initialization.js, never shell commands.
set -eu
export PATH=/system/bin
unset LD_LIBRARY_PATH LD_PRELOAD
umask 077

die() { echo "SFM_ERROR $*" >&2; exit 1; }
sfm_digest() { h=$(sha256sum "$1") || return 1; printf '%s\\n' "\${h%% *}"; }

[ "$(id -u)" = 0 ] || die "需要 Root。请在已授权的 Termux 中运行。"
action=\${1:-install}
case "$action" in check|install|restore) ;; *) die "参数只能是 check、install 或 restore" ;; esac

base=/data/adb
dir=$base/sfm/src/maho
target=$dir/index.html.gz
init_target=$dir/Initialization.js.gz
backup=$base/sfm-panel-before-${safeVer}.gz
init_backup=$base/sfm-initjs-before-${safeVer}.gz

new_index="${newIndexHash}"
new_init="${newInitHash}"

for path in "$base/sfm" "$base/sfm/src" "$dir"; do
  [ -d "$path" ] && [ ! -L "$path" ] || die "未找到标准 SFM 面板目录，或路径为符号链接。"
done
[ -f "$target" ] && [ ! -L "$target" ] || die "找不到面板文件或文件是符号链接。"

current=$(sfm_digest "$target") || die "无法读取面板。"
panel_known=0
case "$current" in
  "$new_index") echo 'SFM_PANEL ${version}'; panel_known=2 ;;
${panelCases}
  *) die '当前面板与已验证的版本不同，已停止，未覆盖。' ;;
esac

if [ "$action" = check ]; then exit 0; fi
if [ "$action" = install ] && [ "$panel_known" = 2 ]; then
  if [ ! -f "$init_target" ] || [ "$(sfm_digest "$init_target")" = "$new_init" ]; then
    echo 'SFM_ALREADY_UPDATED ${version}'
    exit 0
  fi
fi

is_known_panel_hash() {
  case "$1" in
    ${knownPanelList}) return 0 ;;
    *) return 1 ;;
  esac
}

is_known_init_hash() {
  case "$1" in
    ${knownInitList}) return 0 ;;
    *) return 1 ;;
  esac
}

if [ "$action" = restore ]; then
  [ -f "$backup" ] && [ ! -L "$backup" ] || die "没有找到更新前的面板备份（$backup）。"
  backup_hash=$(sfm_digest "$backup") || die "无法读取备份。"
  is_known_panel_hash "$backup_hash" || die "备份校验失败，不是已知历史版本。"
  if [ "$current" = "$backup_hash" ]; then
    echo 'SFM_ALREADY_ORIGINAL'
    exit 0
  fi
  tmp=$(mktemp "$dir/.sfm-${safeVer}.XXXXXX") || die "不能创建暂存文件。"
  cp -p "$target" "$tmp" || { rm -f "$tmp"; die "无法准备回退文件。"; }
  cat "$backup" > "$tmp" || { rm -f "$tmp"; die "写入暂存文件失败。"; }
  [ "$(sfm_digest "$tmp")" = "$backup_hash" ] || { rm -f "$tmp"; die "暂存文件校验失败，未替换。"; }
  mv -f "$tmp" "$target" || { rm -f "$tmp"; die "替换失败。"; }
  [ "$(sfm_digest "$target")" = "$backup_hash" ] || die "写入后校验失败。"

  if [ -f "$init_backup" ] && [ ! -L "$init_backup" ] && [ -f "$init_target" ] && [ ! -L "$init_target" ]; then
    init_bak_hash=$(sfm_digest "$init_backup") || die "无法读取 Initialization.js 备份。"
    if is_known_init_hash "$init_bak_hash"; then
      tmp_init=$(mktemp "$dir/.sfm-init-${safeVer}.XXXXXX") || die "不能创建暂存文件。"
      cp -p "$init_target" "$tmp_init" || { rm -f "$tmp_init"; die "无法准备 Initialization.js 回退文件。"; }
      cat "$init_backup" > "$tmp_init" || { rm -f "$tmp_init"; die "写入失败。"; }
      [ "$(sfm_digest "$tmp_init")" = "$init_bak_hash" ] || { rm -f "$tmp_init"; die "校验失败。"; }
      mv -f "$tmp_init" "$init_target" || { rm -f "$tmp_init"; die "替换失败。"; }
    fi
  fi

  echo 'SFM_RESTORED'
  echo '请重新打开面板或刷新页面。'
  exit 0
fi

# Install path: back up current verified panel if no backup exists yet.
if [ -e "$backup" ] || [ -L "$backup" ]; then
  [ -f "$backup" ] && [ ! -L "$backup" ] || die "已有备份路径异常（非普通文件），已停止。"
  bak_h=$(sfm_digest "$backup") || die "无法读取已有备份。"
  is_known_panel_hash "$bak_h" || die "已有备份不是已知历史版本，未覆盖。"
elif [ "$panel_known" = 1 ]; then
  (set -C; cat "$target" > "$backup") || die "备份写入失败。"
  [ "$(sfm_digest "$backup")" = "$current" ] || die "备份校验失败。"
fi

tmp=$(mktemp "$dir/.sfm-${safeVer}.XXXXXX") || die "不能创建暂存文件。"
cp -p "$target" "$tmp" || { rm -f "$tmp"; die "无法准备新文件。"; }
base64 -d > "$tmp" <<'SFM_PAGE_END'
${wrapBase64(indexGz)}
SFM_PAGE_END

[ "$(sfm_digest "$tmp")" = "$new_index" ] || { rm -f "$tmp"; die "暂存文件校验失败，未替换。"; }
[ "$(sfm_digest "$target")" = "$current" ] || { rm -f "$tmp"; die "面板刚刚被其他程序修改，停止更新。"; }
mv -f "$tmp" "$target" || { rm -f "$tmp"; die "替换失败。"; }
[ "$(sfm_digest "$target")" = "$new_index" ] || die "写入后校验失败。"

# Also update Initialization.js.gz safely if present and matching a known hash.
if [ -f "$init_target" ] && [ ! -L "$init_target" ]; then
  cur_init=$(sfm_digest "$init_target") || die "无法读取 Initialization.js。"
  if [ "$cur_init" != "$new_init" ] && is_known_init_hash "$cur_init"; then
    if [ ! -e "$init_backup" ] && [ ! -L "$init_backup" ]; then
      (set -C; cat "$init_target" > "$init_backup") || die "Initialization.js 备份写入失败。"
    fi
    tmp_init=$(mktemp "$dir/.sfm-init-${safeVer}.XXXXXX") || die "不能创建暂存文件。"
    cp -p "$init_target" "$tmp_init" || { rm -f "$tmp_init"; die "无法准备 Initialization.js 新文件。"; }
    base64 -d > "$tmp_init" <<'SFM_INIT_END'
${wrapBase64(initJsGz)}
SFM_INIT_END
    [ "$(sfm_digest "$tmp_init")" = "$new_init" ] || { rm -f "$tmp_init"; die "Initialization.js 校验失败。"; }
    mv -f "$tmp_init" "$init_target" || { rm -f "$tmp_init"; die "Initialization.js 替换失败。"; }
  fi
fi

echo 'SFM_UPDATED ${version}'
echo '请重新打开面板或刷新页面。'
`;
}
