SKIPUNZIP=1

if [ "${ARCH}" != "arm64" ]; then
  abort "- 不支持的架构，本模块只支持 arm64 架构的设备"
fi

unzip -o "${ZIPFILE}" -x 'META-INF/*' -d "${MODPATH}" >&2
set_perm_recursive "${MODPATH}" 0 0 0755 0644
for sfm_exec in "${MODPATH}/service.sh" "${MODPATH}/post-fs-data.sh" "${MODPATH}/uninstall.sh" "${MODPATH}/keycheck" "${MODPATH}/sfm/sfm-daemon" "${MODPATH}/sfm/singBox"; do
  [ -f "$sfm_exec" ] && set_perm "$sfm_exec" 0 0 0755
done

DATADIR="/data/adb/sfm"
TIMESTAMP=$(date "+%Y%m%d%H%M")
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

start_maho() {
  "${MODPATH}/service.sh"
  sleep 2

  if is_maho_running; then
    ui_print "- 神秘后端启动完成，请访问面板 http://127.0.0.1:23333 或配套 app"
  else
    ui_print "- 神秘后端启动失败，请尝试重启设备或检查 ${DATADIR}/src/log/run.log"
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
    return 0
  fi

  if [ -z "$(pidof singBox 2>/dev/null)" ]; then
    ui_print "- 核心未在运行，将直接更新并重启神秘后端"
    kill_maho
    start_maho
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
      ui_print "- 下次启动时更新"
      return 0
    elif [ "${SIGNAL}" = "41" ] || [ "${SIGNAL}" = "${DEFAULTSIGNAL}" ]; then
      break
    else
      ui_print "- 错误按键，请重新按键"
      sleep 1
    fi
  done

  ui_print "- 立即更新神秘"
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
  start_maho
}

if [ -d "${DATADIR}" ]; then
  ui_print "- 检测到数据目录，开始增量更新"
  FIRSTINSTALL=0

  MODULEPATH=""
  if [ -f "${DATADIR}/src/modulePath" ]; then
    MODULEPATH=$(cat "${DATADIR}/src/modulePath" 2>/dev/null | tr -d '\r\n')
  fi
  if [ -z "${MODULEPATH}" ] || [ ! -f "${MODULEPATH}/module.prop" ]; then
    MODULEPATH="/data/adb/modules/SingBox_For_Magisk"
  fi
  PROPPATH="${MODULEPATH}/module.prop"
  MODULEVERSION=""
  if [ -f "${PROPPATH}" ]; then
    MODULEVERSION=$("${BOXPATH}" awk -F= '/^versionCode=/ {gsub(/[\r[:space:]]/, "", $2); print $2; exit}' "${PROPPATH}")
  fi

  case "${MODULEVERSION}" in
    ''|*[!0-9]*)
      ui_print "- 未检测到旧模块 versionCode，按兼容模式继续增量更新"
      ;;
    *)
      if [ "${MODULEVERSION}" -lt 5 ]; then
        ui_print "*********************************************************"
        ui_print "! 当前模块版本太低，请先升级到 202303042355 再刷写此版本"
        abort    "*********************************************************"
      elif [ "${MODULEVERSION}" -lt 8 ]; then
        ISOLDUI="1"
      fi
      ;;
  esac

  BACKUP_DIR="${DATADIR}.old/${TIMESTAMP}"
  mkdir -p "${BACKUP_DIR}"
  for item in "${DATADIR}"/*; do
    [ -e "$item" ] || continue
    base_item=$(basename "$item")
    [ "$base_item" = "singBox" ] && continue
    mv -f "$item" "${BACKUP_DIR}/"
  done

  mv -f "${MODPATH}/sfm/singBox" "${DATADIR}/singBox.new"
  cp -rf "${MODPATH}/sfm/"* "${DATADIR}/"
  mkdir -p "${DATADIR}/ProxyProviders" "${DATADIR}/RuleProviders" "${DATADIR}/Dashboard" "${DATADIR}/src/FileProviders" "${DATADIR}/src/log"

  [ -f "${BACKUP_DIR}/box.json" ] && cp -f "${BACKUP_DIR}/box.json" "${DATADIR}/box.json"
  for f in "${BACKUP_DIR}/ProxyProviders/"*.json; do
    [ -f "$f" ] && cp -f "$f" "${DATADIR}/ProxyProviders/"
  done
  for f in "${BACKUP_DIR}/RuleProviders/"*.json "${BACKUP_DIR}/RuleProviders/"*.srs; do
    [ -f "$f" ] && cp -f "$f" "${DATADIR}/RuleProviders/"
  done
  if [ -d "${BACKUP_DIR}/Dashboard" ]; then
    rm -rf "${DATADIR}/Dashboard/"*
    cp -rf "${BACKUP_DIR}/Dashboard/"* "${DATADIR}/Dashboard/" 2>/dev/null || true
  fi
  if [ -d "${BACKUP_DIR}/src/FileProviders" ]; then
    cp -rf "${BACKUP_DIR}/src/FileProviders/"* "${DATADIR}/src/FileProviders/" 2>/dev/null || true
  fi
  for f in geosite.db geosite.db.new geoip.db geoip.db.new cache.db config.yaml baseConfig.yaml appLabels.json; do
    [ -f "${BACKUP_DIR}/src/${f}" ] && cp -f "${BACKUP_DIR}/src/${f}" "${DATADIR}/src/${f}"
  done
  if [ -d "${BACKUP_DIR}/src/maho-bg" ]; then
    cp -rf "${BACKUP_DIR}/src/maho-bg" "${DATADIR}/src/"
  fi
  # Keep only the 2 most recent backups to prevent unbounded /data/adb/sfm.old growth
  ls -1d "${DATADIR}.old"/* 2>/dev/null | sort -r | tail -n +3 | while IFS= read -r old_bak; do
    [ -n "$old_bak" ] && rm -rf "$old_bak"
  done
else
  ui_print "- 未检测到数据目录，开始全量安装"
  mkdir -p "${DATADIR}"
  cp -rf "${MODPATH}/sfm/"* "${DATADIR}/"
  mkdir -p "${DATADIR}/ProxyProviders" "${DATADIR}/RuleProviders" "${DATADIR}/Dashboard" "${DATADIR}/src/FileProviders" "${DATADIR}/src/log"
fi

printf '%s\n' "/data/adb/modules/SingBox_For_Magisk" > "${DATADIR}/src/modulePath"

ui_print "- 开始设置安全环境权限"
set_perm_recursive "${DATADIR}" 0 0 0755 0644
[ -f "${DATADIR}/singBox" ] && set_perm "${DATADIR}/singBox" 0 0 0755
[ -f "${DATADIR}/singBox.new" ] && set_perm "${DATADIR}/singBox.new" 0 0 0755
[ -f "${DATADIR}/sfm-daemon" ] && set_perm "${DATADIR}/sfm-daemon" 0 0 0755
[ -f "${DATADIR}/src/config.yaml" ] && set_perm "${DATADIR}/src/config.yaml" 0 0 0600

if [ ! -f "${DATADIR}/src/appLabels.json" ]; then
  ui_print "- 未检测到应用名缓存，使用内置解析器生成"
  "${DATADIR}/sfm-daemon" --gen-labels --dir "${DATADIR}" >/dev/null 2>&1 || true
fi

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

start_process

ui_print "- 开始清理临时文件"
rm -rf "${MODPATH}/sfm"
rm -rf "${MODPATH}/keycheck"
rm -rf "${MODPATH}/handle"
