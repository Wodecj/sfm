#!/bin/sh
DATADIR="/data/adb/sfm"
LOGDIR="${DATADIR}/src/log"
DAEMON_BIN="${DATADIR}/sfm-daemon"
WORKDIR=$(cd "$(dirname "$0")" && pwd)
RAWCONTENT="借助魔法的力量使用 sing-box 进行代理"

update_desc() {
  if [ -f "${WORKDIR}/module.prop" ]; then
    if grep -q '^description=' "${WORKDIR}/module.prop"; then
      sed -i "s|^description=.*|description=$1|" "${WORKDIR}/module.prop"
    else
      printf '\ndescription=%s\n' "$1" >> "${WORKDIR}/module.prop"
    fi
  fi
}

link_ip_forward() {
  local wait_cnt=0
  while [ ! -f /data/misc/net/rt_tables ] && [ "$wait_cnt" -lt 24 ]; do
    sleep 5
    wait_cnt=$((wait_cnt + 1))
  done

  echo 1 > /proc/sys/net/ipv4/ip_forward 2>/dev/null || return 0
  if [ -f /data/misc/net/rt_tables ]; then
    echo 0 > /dev/ip_forward_stub 2>/dev/null || return 0
    chown "$(stat -c '%u:%g' /data/misc/net/rt_tables 2>/dev/null)" /dev/ip_forward_stub 2>/dev/null || true
    chcon "$(stat -Z -c '%C' /data/misc/net/rt_tables 2>/dev/null)" /dev/ip_forward_stub 2>/dev/null || true
    mount -o bind /dev/ip_forward_stub /proc/sys/net/ipv4/ip_forward 2>/dev/null || true
  fi
}

wait_until_login() {
  while [ "$(getprop sys.boot_completed)" != "1" ]; do
    sleep 1
  done

  sleep 5

  local test_file="/sdcard/Android/.CFMTEST"
  true > "$test_file" 2>/dev/null || true

  while [ ! -f "$test_file" ]; do
    true > "$test_file" 2>/dev/null || true
    sleep 1
  done

  rm -f "$test_file"
}

install_app() {
  if [ -f "${WORKDIR}/install" ]; then
    rm -rf "${WORKDIR}/install"
  elif [ -f "${WORKDIR}/base.apk" ]; then
    pm install "${WORKDIR}/base.apk" >/dev/null 2>&1 || true
    rm -rf "${WORKDIR}/base.apk"
  fi
}

if [ -f "${WORKDIR}/start" ]; then
  rm -rf "${WORKDIR}/start"
  link_ip_forward
  wait_until_login
  install_app
fi

PENDING_FILE="${DATADIR}/.pending_upgrade"

read_bind_host() {
  local cfg="${DATADIR}/src/config.yaml"
  local h=""
  if [ -f "${cfg}" ]; then
    h=$(awk '/^[[:space:]]*bindHost[[:space:]]*:/ {sub(/^[^:]*:[[:space:]]*/, ""); gsub(/[\r"'\''[:space:]]/, ""); print; exit}' "${cfg}" 2>/dev/null)
  fi
  case "${h}" in
    ''|'0.0.0.0'|'::'|'[::]'|'localhost'|'127.0.0.1') printf '%s\n' "127.0.0.1" ;;
    *) printf '%s\n' "${h}" ;;
  esac
}

find_wget() {
  if command -v curl >/dev/null 2>&1; then
    printf '%s\n' "curl"
  elif command -v wget >/dev/null 2>&1; then
    printf '%s\n' "wget"
  elif [ -x /data/adb/magisk/busybox ]; then
    printf '%s\n' "/data/adb/magisk/busybox wget"
  elif [ -x /data/adb/ksu/bin/busybox ]; then
    printf '%s\n' "/data/adb/ksu/bin/busybox wget"
  elif [ -x /data/adb/ap/bin/busybox ]; then
    printf '%s\n' "/data/adb/ap/bin/busybox wget"
  elif command -v busybox >/dev/null 2>&1; then
    printf '%s\n' "busybox wget"
  fi
}

probe_http() {
  local host="$1"
  local url="http://${host}:23333/"
  local tool
  tool=$(find_wget)
  case "${tool}" in
    curl)
      curl -fsS --max-time 2 "${url}" >/dev/null 2>&1
      return $?
      ;;
    wget)
      wget -q -T 2 -O /dev/null "${url}" >/dev/null 2>&1
      return $?
      ;;
    *wget)
      # shellcheck disable=SC2086
      ${tool} -q -T 2 -O /dev/null "${url}" >/dev/null 2>&1
      return $?
      ;;
    *)
      return 2
      ;;
  esac
}

wait_daemon_healthy() {
  local host
  local i=0
  local miss=0
  local http_rc=2
  local alive_ok=0
  host=$(read_bind_host)

  while [ "$i" -lt 10 ]; do
    sleep 1
    i=$((i + 1))

    if [ -z "$(pidof sfm-daemon 2>/dev/null)" ]; then
      miss=$((miss + 1))
      [ "$miss" -ge 2 ] && return 1
      continue
    fi
    miss=0

    if [ "${host}" = "127.0.0.1" ]; then
      probe_http "${host}"
      http_rc=$?
      if [ "${http_rc}" -eq 0 ]; then
        sleep 1
        [ -n "$(pidof sfm-daemon 2>/dev/null)" ] && return 0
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

prune_old_backups() {
  local root="${DATADIR}.old"
  [ -d "${root}" ] || return 0
  ls -1d "${root}"/[0-9]* 2>/dev/null | LC_ALL=C sort -r | tail -n +3 | while IFS= read -r old_bak; do
    [ -n "${old_bak}" ] && rm -rf "${old_bak}"
  done
}

rollback_pending_upgrade() {
  local pfile="$1"
  local backup_dir=""
  local failed_dir="${DATADIR}.failed.$$"
  local pid

  backup_dir=$(awk -F= '/^backup_dir=/ {sub(/^backup_dir=/, ""); print; exit}' "${pfile}" 2>/dev/null | tr -d '\r\n')
  if [ -z "${backup_dir}" ] || [ ! -d "${backup_dir}" ] || [ ! -f "${backup_dir}/.sfm-backup-complete" ]; then
    rm -f "${pfile}"
    return 1
  fi

  for pid in $(pidof sfm-daemon 2>/dev/null); do
    kill "$pid" 2>/dev/null || true
  done
  sleep 1
  for pid in $(pidof sfm-daemon 2>/dev/null); do
    [ -d "/proc/${pid}" ] && kill -9 "$pid" 2>/dev/null || true
  done

  if [ -e "${DATADIR}" ]; then
    rm -rf "${failed_dir}"
    if ! mv "${DATADIR}" "${failed_dir}"; then
      return 1
    fi
  fi

  if ! mv "${backup_dir}" "${DATADIR}"; then
    if [ -d "${failed_dir}" ] && [ ! -e "${DATADIR}" ]; then
      mv "${failed_dir}" "${DATADIR}" 2>/dev/null || true
    fi
    return 1
  fi

  mkdir -p "${LOGDIR}"
  if [ -f "${failed_dir}/src/log/run.log" ]; then
    cp -f "${failed_dir}/src/log/run.log" "${LOGDIR}/upgrade-failed.log" 2>/dev/null || true
  fi
  rm -rf "${failed_dir}"
  rm -f "${DATADIR}/.pending_upgrade" "${DATADIR}/.sfm-backup-complete"

  if [ -f "${DATADIR}/.sfm-old-module.prop" ]; then
    cp -f "${DATADIR}/.sfm-old-module.prop" "${WORKDIR}/module.prop" 2>/dev/null || true
    rm -f "${DATADIR}/.sfm-old-module.prop"
  fi

  [ -f "${DAEMON_BIN}" ] && chmod 0755 "${DAEMON_BIN}" 2>/dev/null || true
  [ -f "${DATADIR}/singBox" ] && chmod 0755 "${DATADIR}/singBox" 2>/dev/null || true
  [ -f "${DATADIR}/src/config.yaml" ] && chmod 0600 "${DATADIR}/src/config.yaml" 2>/dev/null || true
  return 0
}

launch_daemon() {
  mkdir -p "${LOGDIR}"
  [ -f "${DATADIR}/singBox" ] && chmod 0755 "${DATADIR}/singBox" 2>/dev/null || true
  [ -f "${DATADIR}/src/config.yaml" ] && chmod 0600 "${DATADIR}/src/config.yaml" 2>/dev/null || true
  [ -f "${LOGDIR}/run.log" ] && mv -f "${LOGDIR}/run.log" "${LOGDIR}/run.log.old"
  nohup "${DAEMON_BIN}" --dir "${DATADIR}" >/dev/null 2>"${LOGDIR}/run.log" &
}

if [ ! -f "${DAEMON_BIN}" ]; then
  if [ -f "${PENDING_FILE}" ] && rollback_pending_upgrade "${PENDING_FILE}"; then
    if [ -x "${DAEMON_BIN}" ]; then
      update_desc "[新版本缺失守护进程已自动回退]${RAWCONTENT}"
      launch_daemon
      exit 0
    fi
  fi
  update_desc "[缺少 sfm-daemon]${RAWCONTENT}"
  exit 1
fi

chmod 0755 "${DAEMON_BIN}" 2>/dev/null || true
if [ ! -x "${DAEMON_BIN}" ]; then
  if [ -f "${PENDING_FILE}" ] && rollback_pending_upgrade "${PENDING_FILE}"; then
    if [ -x "${DAEMON_BIN}" ]; then
      update_desc "[新版本守护进程异常已自动回退]${RAWCONTENT}"
      launch_daemon
      exit 0
    fi
  fi
  update_desc "[sfm-daemon 无执行权限]${RAWCONTENT}"
  exit 1
fi

if [ -f "${PENDING_FILE}" ]; then
  launch_daemon
  if wait_daemon_healthy; then
    rm -f "${PENDING_FILE}"
    prune_old_backups
    update_desc "[环境正常]${RAWCONTENT}"
  elif rollback_pending_upgrade "${PENDING_FILE}"; then
    update_desc "[新版本启动失败已自动回退]${RAWCONTENT}"
    [ -x "${DAEMON_BIN}" ] && launch_daemon
  else
    update_desc "[新版本启动失败]${RAWCONTENT}"
    exit 1
  fi
else
  update_desc "[环境正常]${RAWCONTENT}"
  launch_daemon
fi
