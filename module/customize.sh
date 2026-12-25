SKIPUNZIP=1

if [ "${ARCH}" != "arm64" ]; then
  abort "- 不支持的架构，本模块只支持 arm64 架构的设备"
fi

if ! unzip -o "${ZIPFILE}" -x 'META-INF/*' -d "${MODPATH}" >&2; then
  abort "! 安装包解压失败（可能下载不完整，请重新下载后刷入）"
fi
set_perm_recursive "${MODPATH}" 0 0 0755 0644
for sfm_exec in "${MODPATH}/service.sh" "${MODPATH}/post-fs-data.sh" "${MODPATH}/uninstall.sh" "${MODPATH}/keycheck" "${MODPATH}/sfm/sfm-daemon" "${MODPATH}/sfm/singBox"; do
  [ -f "$sfm_exec" ] && set_perm "$sfm_exec" 0 0 0755
done

DATADIR="/data/adb/sfm"
BACKUP_ROOT="${DATADIR}.old"
BACKUP_DIR=""
STAGE_DIR=""
UPGRADE_SWAPPED=0
UPGRADE_COMMITTED=0
UPGRADE_ROLLED_BACK=0
OLD_MODULEPATH=""
OLD_MODULEVERSION=""
TIMESTAMP=$(date "+%Y%m%d%H%M%S")
PACKAGELIST="/data/system/packages.list"
BOXPATH="busybox"
FIRSTINSTALL=1

if [ -z "${BOOTMODE}" ] || [ "${BOOTMODE}" = "false" ]; then
  ui_print "*********************************************************"
  ui_print "! 从 Recovery 安装是不被支持的"
  ui_print "! 请从 Magisk/KernelSU/APatch app 安装"
  abort    "*********************************************************"
fi

if [ -n "${KSU}" ]; then
  BOXPATH="/data/adb/ksu/bin/busybox"
  ui_print "- 刷写过程在 KernelSU 环境下运行"
elif [ -n "${APATCH}" ]; then
  BOXPATH="/data/adb/ap/bin/busybox"
  ui_print "- 刷写过程在 APatch 环境下运行"
elif [ -n "${MAGISK_VER_CODE}" ]; then
  BOXPATH="/data/adb/magisk/busybox"
  ui_print "- 刷写过程在 Magisk 环境下运行"
else
  ui_print "*********************************************************"
  ui_print "! 不支持的安装环境，请在 Magisk/KernelSU/APatch 环境下刷写本模块"
  abort    "*********************************************************"
fi

sfm_pkg_installed() {
  [ -r "${PACKAGELIST}" ] && grep -Eq "^$1[[:space:]]" "${PACKAGELIST}"
}

ui_print "- [SFM-DIAG] 检查内置纯 Go 守护进程（无需 Termux / Node.js / aapt）"
if [ ! -x "${MODPATH}/sfm/sfm-daemon" ]; then
  abort "! 缺少 sfm-daemon 可执行文件，请重新下载完整模块包"
fi
if sfm_ver=$("${MODPATH}/sfm/sfm-daemon" --version 2>&1); then
  ui_print "- [SFM-DIAG] 内置守护进程正常: ${sfm_ver}"
else
  abort "! [SFM-DIAG] sfm-daemon 无法在当前设备运行: ${sfm_ver}"
fi

DEFAULTSIGNAL=$("${BOXPATH}" timeout 0.00001s "${MODPATH}/keycheck" >/dev/null 2>&1; echo $?)
ISOLDUI="0"

install_app() {
  local maho="webapp.shenmi"
  local SIGNAL=""
  local old_vc=""

  if sfm_pkg_installed "${maho}"; then
    old_vc=$(dumpsys package "${maho}" 2>/dev/null | "${BOXPATH}" awk '/versionCode=/ {sub(/.*versionCode=/, ""); sub(/[^0-9].*/, ""); print; exit}')
    case "${old_vc}" in
      ''|*[!0-9]*) old_vc=0 ;;
    esac
    # Upgrade seamlessly when newer open-source APK (versionCode >= 100) is bundled
    if [ "${old_vc}" -lt 100 ]; then
      ui_print "- 检测到旧版神秘 app (versionCode=${old_vc})，正在升级为新版开源 WebView app"
      if pm install -r "${MODPATH}/base.apk" >/dev/null 2>&1; then
        rm -rf "${MODPATH}/base.apk"
        return 0
      fi
      # Signature changed from legacy third-party shell -> uninstall old shell then install new open-source APK
      ui_print "- 签名已切换至开源签名，自动替换旧壳（配置与后端背景不受影响）"
      pm uninstall "${maho}" >/dev/null 2>&1 || true
      if pm install "${MODPATH}/base.apk" >/dev/null 2>&1; then
        rm -rf "${MODPATH}/base.apk"
      else
        ui_print "- 替换失败，将在下次系统启动时自动安装"
      fi
      return 0
    fi
    if pm install -r "${MODPATH}/base.apk" >/dev/null 2>&1; then
      ui_print "- 已升级神秘 app"
    elif [ "${ISOLDUI}" != "0" ]; then
      ui_print "- 已安装神秘 app，将自动清除 app 缓存"
      pm clear "${maho}" >/dev/null 2>&1 || true
    fi
    rm -rf "${MODPATH}/base.apk"
    return 0
  fi

  while true; do
    ui_print "*********************************************************"
    ui_print "- 未安装神秘 app，请根据提示按下相应按键，你将有 10s 的反应时间"
    ui_print "- 音量下/音量 -：安装神秘 app（默认响应）"
    ui_print "- 音量上/音量 +：跳过"
    ui_print "*********************************************************"

    SIGNAL=$("${BOXPATH}" timeout 10s "${MODPATH}/keycheck" >/dev/null 2>&1; echo $?)

    if [ "${SIGNAL}" = "42" ]; then
      ui_print "- 跳过"
      rm -rf "${MODPATH}/base.apk"
      return 0
    elif [ "${SIGNAL}" = "41" ] || [ "${SIGNAL}" = "${DEFAULTSIGNAL}" ]; then
      break
    else
      ui_print "- 错误按键，请重新按键"
      sleep 1
    fi
  done

  ui_print "- 安装神秘 app"
  pm install "${MODPATH}/base.apk" >/dev/null 2>&1 || true
  if ! sfm_pkg_installed "${maho}"; then
    ui_print "- 安装失败，将在下次系统启动时自动安装"
  else
    rm -rf "${MODPATH}/base.apk"
  fi
}

find_maho_pids() {
  local pid cmd
  for pid in $(pidof sfm-daemon 2>/dev/null); do
    printf '%s\n' "$pid"
  done
  # Also detect legacy Termux Node.js daemon when upgrading from pre-P2-2 releases
  for pid in $(pidof node 2>/dev/null); do
    if [ -r "/proc/${pid}/cmdline" ]; then
      cmd=$(tr '\0' ' ' < "/proc/${pid}/cmdline" 2>/dev/null)
      case "$cmd" in
        *"/data/adb/sfm/bundle"*|*"sfm/bundle"*)
          printf '%s\n' "$pid"
          ;;
      esac
    fi
  done
}

kill_maho() {
  local pids pid
  pids=$(find_maho_pids)
  if [ -n "$pids" ]; then
    for pid in $pids; do
      kill "$pid" 2>/dev/null || true
    done
    sleep 2
    for pid in $pids; do
      if [ -d "/proc/${pid}" ]; then
        kill -9 "$pid" 2>/dev/null || true
      fi
    done
  fi
}

is_maho_running() {
  [ -n "$(find_maho_pids)" ]
}

read_bind_host() {
  local cfg="${DATADIR}/src/config.yaml"
  local h=""
  if [ -f "${cfg}" ]; then
    h=$("${BOXPATH}" awk '/^[[:space:]]*bindHost[[:space:]]*:/ {sub(/^[^:]*:[[:space:]]*/, ""); gsub(/[\r"'\''[:space:]]/, ""); print; exit}' "${cfg}")
  fi
  case "${h}" in
    ''|'0.0.0.0'|'::'|'[::]'|'localhost'|'127.0.0.1') printf '%s\n' "127.0.0.1" ;;
    *) printf '%s\n' "${h}" ;;
  esac
}

probe_maho_http() {
  local host="$1"
  local url="http://${host}:23333/"
  if command -v curl >/dev/null 2>&1; then
    curl -fsS --max-time 2 "${url}" >/dev/null 2>&1
    return $?
  elif "${BOXPATH}" wget --help >/dev/null 2>&1; then
    "${BOXPATH}" wget -q -T 2 -O /dev/null "${url}" >/dev/null 2>&1
    return $?
  fi
  return 2
}

wait_maho_healthy() {
  local host
  local i=0
  local miss=0
  local http_rc=2
  local alive_ok=0
  host=$(read_bind_host)

  while [ "$i" -lt 10 ]; do
    sleep 1
    i=$((i + 1))

    if ! is_maho_running; then
      miss=$((miss + 1))
      if [ "$miss" -ge 2 ]; then
        return 1
      fi
      continue
    fi
    miss=0

    # Only probe HTTP on loopback; custom LAN bindHost may be offline during flashing
    if [ "${host}" = "127.0.0.1" ]; then
      probe_maho_http "${host}"
      http_rc=$?
      if [ "${http_rc}" -eq 0 ]; then
        sleep 1
        is_maho_running && return 0
        return 1
      elif [ "${http_rc}" -eq 2 ]; then
        alive_ok=$((alive_ok + 1))
        [ "${alive_ok}" -ge 3 ] && return 0
      fi
    else
      alive_ok=$((alive_ok + 1))
      [ "${alive_ok}" -ge 3 ] && return 0
    fi
  done

  return 1
}

copy_tree_contents() {
  local src="$1"
  local dst="$2"
  [ -d "${src}" ] || return 0
  mkdir -p "${dst}" || return 1
  if [ -n "$(ls -A "${src}" 2>/dev/null)" ]; then
    cp -rp "${src}/." "${dst}/" || return 1
  fi
  return 0
}

apply_datadir_perms() {
  local target="$1"
  set_perm_recursive "${target}" 0 0 0755 0644 || return 1
  [ -f "${target}/singBox" ] && { set_perm "${target}/singBox" 0 0 0755 || return 1; }
  [ -f "${target}/singBox.new" ] && { set_perm "${target}/singBox.new" 0 0 0755 || return 1; }
  [ -f "${target}/sfm-daemon" ] && { set_perm "${target}/sfm-daemon" 0 0 0755 || return 1; }
  [ -f "${target}/src/config.yaml" ] && { set_perm "${target}/src/config.yaml" 0 0 0600 || return 1; }
  return 0
}

make_backup_dir() {
  local candidate="${BACKUP_ROOT}/${TIMESTAMP}"
  local suffix=1
  while [ -e "${candidate}" ]; do
    candidate="${BACKUP_ROOT}/${TIMESTAMP}-${suffix}"
    suffix=$((suffix + 1))
  done
  printf '%s\n' "${candidate}"
}

prune_old_backups() {
  [ -d "${BACKUP_ROOT}" ] || return 0
  ls -1d "${BACKUP_ROOT}"/[0-9]* 2>/dev/null | LC_ALL=C "${BOXPATH}" sort -r | tail -n +3 | while IFS= read -r old_bak; do
    [ -n "${old_bak}" ] && rm -rf "${old_bak}"
  done
}

rollback_upgrade() {
  local reason="${1:-升级失败}"
  local failed_dir="${DATADIR}.failed.$$"

  if [ "${UPGRADE_ROLLED_BACK}" = "1" ]; then
    return 0
  fi
  UPGRADE_ROLLED_BACK=1

  ui_print "! [SFM-ROLLBACK] ${reason}，正在完整回退到升级前版本..."
  kill_maho

  if [ -n "${STAGE_DIR}" ] && [ -d "${STAGE_DIR}" ]; then
    rm -rf "${STAGE_DIR}"
  fi

  if [ -z "${BACKUP_DIR}" ] || [ ! -d "${BACKUP_DIR}" ]; then
    ui_print "! [SFM-ROLLBACK] 未找到可用备份目录，无法自动回退"
    return 1
  fi

  if [ -e "${DATADIR}" ]; then
    rm -rf "${failed_dir}"
    if ! mv "${DATADIR}" "${failed_dir}"; then
      ui_print "! [SFM-ROLLBACK] 无法移出故障目录 ${DATADIR}，旧版本备份保留在 ${BACKUP_DIR}"
      return 1
    fi
  fi

  if ! mv "${BACKUP_DIR}" "${DATADIR}"; then
    if [ -d "${failed_dir}" ] && [ ! -e "${DATADIR}" ]; then
      mv "${failed_dir}" "${DATADIR}" 2>/dev/null || true
    fi
    ui_print "! [SFM-ROLLBACK] 无法恢复备份目录 ${BACKUP_DIR}"
    return 1
  fi

  mkdir -p "${DATADIR}/src/log"
  if [ -f "${failed_dir}/src/log/run.log" ]; then
    cp -f "${failed_dir}/src/log/run.log" "${DATADIR}/src/log/upgrade-failed.log" 2>/dev/null || true
  fi
  rm -rf "${failed_dir}"
  rm -f "${DATADIR}/.pending_upgrade" "${DATADIR}/.sfm-backup-complete" "${DATADIR}/.sfm-old-module.prop"

  apply_datadir_perms "${DATADIR}" >/dev/null 2>&1 || true

  # Restart previous backend if available
  if [ -n "${OLD_MODULEPATH}" ] && [ -f "${OLD_MODULEPATH}/service.sh" ]; then
    chmod 0755 "${OLD_MODULEPATH}/service.sh" 2>/dev/null || true
    "${OLD_MODULEPATH}/service.sh" >/dev/null 2>&1 || true
  elif [ -x "${DATADIR}/sfm-daemon" ]; then
    nohup "${DATADIR}/sfm-daemon" --dir "${DATADIR}" >/dev/null 2>"${DATADIR}/src/log/run.log" &
  fi
  sleep 2
  if is_maho_running; then
    ui_print "- [SFM-ROLLBACK] 已完整回退并恢复旧版神秘后端运行"
  else
    ui_print "! [SFM-ROLLBACK] 已完整回退数据目录，但旧版后端未立即恢复，请重启设备"
  fi
  return 0
}

sfm_on_exit() {
  local rc=$?
  trap - EXIT
  if [ "${UPGRADE_SWAPPED}" = "1" ] && [ "${UPGRADE_COMMITTED}" != "1" ] && [ "${UPGRADE_ROLLED_BACK}" != "1" ]; then
    rollback_upgrade "升级过程异常中断 (exit=${rc})"
  elif [ -n "${STAGE_DIR}" ] && [ -d "${STAGE_DIR}" ]; then
    rm -rf "${STAGE_DIR}"
  fi
  exit "${rc}"
}
trap sfm_on_exit EXIT

start_maho() {
  if ! "${MODPATH}/service.sh"; then
    ui_print "! 神秘后端启动脚本执行失败"
    return 1
  fi

  if wait_maho_healthy; then
    ui_print "- 神秘后端启动完成，请访问面板 http://127.0.0.1:23333 或配套 app"
    return 0
  else
    ui_print "! 神秘后端启动失败或健康检查未通过，请查看 ${DATADIR}/src/log/run.log"
    return 1
  fi
}

key="node"
if [ -f "${DATADIR}/src/config.yaml" ]; then
  key=$("${BOXPATH}" awk '/^[[:space:]]*authorizationKey[[:space:]]*:/ {sub(/^[^:]*:[[:space:]]*/, ""); gsub(/[\r"'\'']/, ""); print; exit}' "${DATADIR}/src/config.yaml")
fi
[ -z "${key}" ] && key="node"

start_process() {
  local SIGNAL=""
  touch "${MODPATH}/install"

  if [ "${FIRSTINSTALL}" = "1" ]; then
    ui_print "- 首次安装完成，重启设备后将自动启动神秘后端"
    kill_maho
    UPGRADE_COMMITTED=1
    return 0
  fi

  if [ -z "$(pidof singBox 2>/dev/null)" ]; then
    ui_print "- 核心未在运行，将直接更新并重启神秘后端"
    rm -f "${DATADIR}/.pending_upgrade"
    kill_maho
    if ! start_maho; then
      rollback_upgrade "新版神秘后端启动失败"
      abort "! 升级失败，已自动回退到升级前版本（故障日志：${DATADIR}/src/log/upgrade-failed.log）"
    fi
    UPGRADE_COMMITTED=1
    prune_old_backups
    return 0
  fi

  while true; do
    ui_print "*********************************************************"
    ui_print "- 核心正在运行，请根据提示按下相应按键，你将有 10s 的反应时间"
    ui_print "- 音量下/音量 -：立即更新神秘（默认响应）"
    ui_print "- 音量上/音量 +：下次启动时更新"
    ui_print "*********************************************************"

    SIGNAL=$("${BOXPATH}" timeout 10s "${MODPATH}/keycheck" >/dev/null 2>&1; echo $?)

    if [ "${SIGNAL}" = "42" ]; then
      ui_print "- 下次启动时更新（已保留完整备份，重启后启动失败将自动回退）"
      {
        printf 'backup_dir=%s\n' "${BACKUP_DIR}"
        printf 'module_path=%s\n' "${OLD_MODULEPATH}"
      } > "${DATADIR}/.pending_upgrade"
      UPGRADE_COMMITTED=1
      return 0
    elif [ "${SIGNAL}" = "41" ] || [ "${SIGNAL}" = "${DEFAULTSIGNAL}" ]; then
      break
    else
      ui_print "- 错误按键，请重新按键"
      sleep 1
    fi
  done

  ui_print "- 立即更新神秘"
  rm -f "${DATADIR}/.pending_upgrade"
  if is_maho_running; then
    if command -v curl >/dev/null 2>&1; then
      curl -sS --max-time 5 "http://127.0.0.1:23333/api/kernel" \
        -H "authorization: ${key}" \
        -H "Content-Type: application/json" \
        -d '{"method":"stop"}' >/dev/null 2>&1 || true
      sleep 1
    fi
    kill_maho
  fi
  if [ -n "$(pidof singBox 2>/dev/null)" ]; then
    killall singBox 2>/dev/null || true
    sleep 1
    killall -9 singBox 2>/dev/null || true
  fi

  ui_print "- 已关闭核心和神秘后端，现在开始重新启动"
  if ! start_maho; then
    rollback_upgrade "新版神秘后端启动失败"
    abort "! 升级失败，已自动回退到升级前版本（故障日志：${DATADIR}/src/log/upgrade-failed.log）"
  fi
  UPGRADE_COMMITTED=1
  prune_old_backups
}

stage_upgrade() {
  local had_config=0
  local had_box=0
  local had_singbox=0
  local orig_cfg_size=0
  local new_cfg_size=0
  local f

  [ -s "${DATADIR}/src/config.yaml" ] && had_config=1 && orig_cfg_size=$(wc -c < "${DATADIR}/src/config.yaml" 2>/dev/null | tr -d '[:space:]')
  [ -f "${DATADIR}/box.json" ] && had_box=1
  [ -f "${DATADIR}/singBox" ] && had_singbox=1

  STAGE_DIR="${DATADIR}.stage.$$"
  rm -rf "${STAGE_DIR}"
  mkdir -p "${STAGE_DIR}" || return 1

  cp -rp "${MODPATH}/sfm/." "${STAGE_DIR}/" || return 1
  mkdir -p "${STAGE_DIR}/ProxyProviders" "${STAGE_DIR}/RuleProviders" "${STAGE_DIR}/Dashboard" "${STAGE_DIR}/src/FileProviders" "${STAGE_DIR}/src/log" || return 1

  # Preserve existing singBox binary while staging incoming binary as singBox.new
  if [ "${had_singbox}" -eq 1 ]; then
    cp -pf "${DATADIR}/singBox" "${STAGE_DIR}/singBox" || return 1
    if [ -f "${MODPATH}/sfm/singBox" ]; then
      cp -pf "${MODPATH}/sfm/singBox" "${STAGE_DIR}/singBox.new" || return 1
    fi
  fi

  [ -f "${DATADIR}/box.json" ] && { cp -pf "${DATADIR}/box.json" "${STAGE_DIR}/box.json" || return 1; }
  copy_tree_contents "${DATADIR}/ProxyProviders" "${STAGE_DIR}/ProxyProviders" || return 1
  copy_tree_contents "${DATADIR}/RuleProviders" "${STAGE_DIR}/RuleProviders" || return 1
  if [ -d "${DATADIR}/Dashboard" ] && [ -n "$(ls -A "${DATADIR}/Dashboard" 2>/dev/null)" ]; then
    rm -rf "${STAGE_DIR}/Dashboard" || return 1
    mkdir -p "${STAGE_DIR}/Dashboard" || return 1
    copy_tree_contents "${DATADIR}/Dashboard" "${STAGE_DIR}/Dashboard" || return 1
  fi
  copy_tree_contents "${DATADIR}/src/FileProviders" "${STAGE_DIR}/src/FileProviders" || return 1
  for f in geosite.db geosite.db.new geoip.db geoip.db.new cache.db config.yaml baseConfig.yaml appLabels.json; do
    if [ -f "${DATADIR}/src/${f}" ]; then
      cp -pf "${DATADIR}/src/${f}" "${STAGE_DIR}/src/${f}" || return 1
    fi
  done
  copy_tree_contents "${DATADIR}/src/maho-bg" "${STAGE_DIR}/src/maho-bg" || return 1
  copy_tree_contents "${DATADIR}/src/log" "${STAGE_DIR}/src/log" || return 1

  printf '%s\n' "/data/adb/modules/SingBox_For_Magisk" > "${STAGE_DIR}/src/modulePath" || return 1

  apply_datadir_perms "${STAGE_DIR}" || return 1

  if [ ! -f "${STAGE_DIR}/src/appLabels.json" ]; then
    ui_print "- 未检测到应用名缓存，使用内置解析器生成"
    "${STAGE_DIR}/sfm-daemon" --gen-labels --dir "${STAGE_DIR}" >/dev/null 2>&1 || true
  fi

  # Verify staged directory integrity before swapping out live data
  if [ ! -x "${STAGE_DIR}/sfm-daemon" ] || ! "${STAGE_DIR}/sfm-daemon" --version >/dev/null 2>&1; then
    return 1
  fi
  if [ "${had_config}" -eq 1 ]; then
    [ -s "${STAGE_DIR}/src/config.yaml" ] || return 1
    new_cfg_size=$(wc -c < "${STAGE_DIR}/src/config.yaml" 2>/dev/null | tr -d '[:space:]')
    if [ "${orig_cfg_size}" != "${new_cfg_size}" ]; then
      return 1
    fi
  fi
  if [ "${had_box}" -eq 1 ] && [ ! -f "${STAGE_DIR}/box.json" ]; then
    return 1
  fi
  if [ "${had_singbox}" -eq 1 ] && [ ! -f "${STAGE_DIR}/singBox" ]; then
    return 1
  fi
  return 0
}

if [ -d "${DATADIR}" ]; then
  ui_print "- 检测到数据目录，开始增量更新（预构建校验 + 完整备份回退）"
  FIRSTINSTALL=0

  OLD_MODULEPATH=""
  if [ -f "${DATADIR}/src/modulePath" ]; then
    OLD_MODULEPATH=$(cat "${DATADIR}/src/modulePath" 2>/dev/null | tr -d '\r\n')
  fi
  if [ -z "${OLD_MODULEPATH}" ] || [ ! -f "${OLD_MODULEPATH}/module.prop" ]; then
    OLD_MODULEPATH="/data/adb/modules/SingBox_For_Magisk"
  fi
  PROPPATH="${OLD_MODULEPATH}/module.prop"
  OLD_MODULEVERSION=""
  if [ -f "${PROPPATH}" ]; then
    OLD_MODULEVERSION=$("${BOXPATH}" awk -F= '/^versionCode=/ {gsub(/[\r[:space:]]/, "", $2); print $2; exit}' "${PROPPATH}")
  fi

  case "${OLD_MODULEVERSION}" in
    ''|*[!0-9]*)
      ui_print "- 未检测到旧模块 versionCode，按兼容模式继续增量更新"
      ;;
    *)
      if [ "${OLD_MODULEVERSION}" -lt 5 ]; then
        ui_print "*********************************************************"
        ui_print "! 当前模块版本太低，请先升级到 202303042355 再刷写此版本"
        abort    "*********************************************************"
      elif [ "${OLD_MODULEVERSION}" -lt 8 ]; then
        ISOLDUI="1"
      fi
      ;;
  esac

  if ! stage_upgrade; then
    rm -rf "${STAGE_DIR}"
    STAGE_DIR=""
    abort "! 预构建新版本数据目录失败（可能空间不足或文件校验未通过），原版本未作任何改动"
  fi

  mkdir -p "${BACKUP_ROOT}" || {
    rm -rf "${STAGE_DIR}"
    STAGE_DIR=""
    abort "! 无法创建备份目录 ${BACKUP_ROOT}，原版本未作任何改动"
  }
  BACKUP_DIR=$(make_backup_dir)

  if ! mv "${DATADIR}" "${BACKUP_DIR}"; then
    rm -rf "${STAGE_DIR}"
    STAGE_DIR=""
    abort "! 无法备份原数据目录至 ${BACKUP_DIR}，原版本未作任何改动"
  fi

  if ! mv "${STAGE_DIR}" "${DATADIR}"; then
    mv "${BACKUP_DIR}" "${DATADIR}" 2>/dev/null || true
    rm -rf "${STAGE_DIR}"
    STAGE_DIR=""
    abort "! 切换新版本数据目录失败，已立即回退到升级前版本"
  fi
  STAGE_DIR=""
  UPGRADE_SWAPPED=1

  # Mark backup snapshot as complete for rollback verification
  {
    printf 'timestamp=%s\n' "${TIMESTAMP}"
    printf 'old_module_version=%s\n' "${OLD_MODULEVERSION}"
    printf 'old_module_path=%s\n' "${OLD_MODULEPATH}"
    printf 'complete=1\n'
  } > "${BACKUP_DIR}/.sfm-backup-complete" 2>/dev/null || true
  [ -f "${PROPPATH}" ] && cp -pf "${PROPPATH}" "${BACKUP_DIR}/.sfm-old-module.prop" 2>/dev/null || true
  ui_print "- 已创建完整升级前备份: ${BACKUP_DIR}"
else
  ui_print "- 未检测到数据目录，开始全量安装"
  mkdir -p "${DATADIR}"
  cp -rf "${MODPATH}/sfm/"* "${DATADIR}/"
  mkdir -p "${DATADIR}/ProxyProviders" "${DATADIR}/RuleProviders" "${DATADIR}/Dashboard" "${DATADIR}/src/FileProviders" "${DATADIR}/src/log"
  printf '%s\n' "/data/adb/modules/SingBox_For_Magisk" > "${DATADIR}/src/modulePath"
fi

ui_print "- 开始设置安全环境权限"
if [ "${FIRSTINSTALL}" = "1" ]; then
  apply_datadir_perms "${DATADIR}"
fi
[ -f "${DATADIR}/singBox" ] && set_perm "${DATADIR}/singBox" 0 0 0755
[ -f "${DATADIR}/singBox.new" ] && set_perm "${DATADIR}/singBox.new" 0 0 0755
[ -f "${DATADIR}/sfm-daemon" ] && set_perm "${DATADIR}/sfm-daemon" 0 0 0755
[ -f "${DATADIR}/src/config.yaml" ] && set_perm "${DATADIR}/src/config.yaml" 0 0 0600

if [ ! -f "${DATADIR}/src/appLabels.json" ]; then
  ui_print "- 未检测到应用名缓存，使用内置解析器生成"
  "${DATADIR}/sfm-daemon" --gen-labels --dir "${DATADIR}" >/dev/null 2>&1 || true
fi

start_process

if [ -n "${KSU}" ]; then
  ui_print "- KernelSU 支持模块 WebUI，跳过安装配套 app（不再清除管理器数据）"
  rm -rf "${MODPATH}/base.apk"
  rm -f "${DATADIR}/clear.sh"
elif [ -n "${APATCH}" ]; then
  ui_print "- APatch 支持模块 WebUI，跳过安装配套 app（不再清除管理器数据）"
  rm -rf "${MODPATH}/base.apk"
  rm -f "${DATADIR}/clear.sh"
else
  rm -rf "${MODPATH}/webroot"
  install_app
fi

ui_print "- 开始清理临时文件"
rm -rf "${MODPATH}/sfm"
rm -rf "${MODPATH}/keycheck"
rm -rf "${MODPATH}/handle"
