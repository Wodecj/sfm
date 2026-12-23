#!/bin/sh
DATADIR="/data/adb/sfm"
LOGDIR="${DATADIR}/src/log"
PACKAGELIST="/data/system/packages.list"
TERMUXPKGNAME="com.termux"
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

if [ ! -r "${PACKAGELIST}" ] || ! grep -Eq "^${TERMUXPKGNAME}[[:space:]]" "${PACKAGELIST}"; then
  update_desc "[缺少 termux]${RAWCONTENT}"
  exit 1
fi

export PATH=/data/data/com.termux/files/usr/bin:/data/data/com.termux/files/usr/bin/applets:$PATH
export LD_LIBRARY_PATH=/data/data/com.termux/files/usr/lib

if sfm_packages=$(dpkg -l 2>&1); then
  if ! printf '%s\n' "$sfm_packages" | grep -Eq '^ii[[:space:]]+nodejs(-lts|-current)?(:[^[:space:]]+)?[[:space:]]'; then
    update_desc "[缺少 node]${RAWCONTENT}"
    exit 1
  fi
  if ! printf '%s\n' "$sfm_packages" | grep -Eq '^ii[[:space:]]+aapt(:[^[:space:]]+)?[[:space:]]'; then
    update_desc "[缺少 aapt]${RAWCONTENT}"
    exit 1
  fi
else
  update_desc "[Termux 依赖检查失败]${RAWCONTENT}"
  exit 1
fi
unset sfm_packages

NODE_BIN="/data/data/com.termux/files/usr/bin/node"
AAPT_BIN="/data/data/com.termux/files/usr/bin/aapt"

if [ ! -x "${NODE_BIN}" ] || ! "${NODE_BIN}" -v >/dev/null 2>&1; then
  update_desc "[node 环境损坏]${RAWCONTENT}"
  exit 1
fi
if [ ! -x "${AAPT_BIN}" ] || ! "${AAPT_BIN}" v >/dev/null 2>&1; then
  update_desc "[aapt 环境损坏]${RAWCONTENT}"
  exit 1
fi

mkdir -p "${LOGDIR}"
[ -f "${DATADIR}/singBox" ] && chmod 0755 "${DATADIR}/singBox" 2>/dev/null || true
[ -f "${DATADIR}/src/config.yaml" ] && chmod 0600 "${DATADIR}/src/config.yaml" 2>/dev/null || true

update_desc "[环境正常]${RAWCONTENT}"
[ -f "${LOGDIR}/run.log" ] && mv -f "${LOGDIR}/run.log" "${LOGDIR}/run.log.old"
nohup "${NODE_BIN}" "${DATADIR}/bundle" >/dev/null 2>"${LOGDIR}/run.log" &
