#!/usr/bin/env bash
# Zero-Gradle builder for the minimal open-source SFM Android WebView companion APK (targetSdk 35).
# Requires Android SDK (ANDROID_HOME or ANDROID_SDK_ROOT) + JDK 17 (javac, keytool).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
SDK_DIR="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}"
if [ -z "${SDK_DIR}" ] || [ ! -d "${SDK_DIR}" ]; then
  echo "ERROR: ANDROID_HOME / ANDROID_SDK_ROOT is not set or does not exist." >&2
  exit 1
fi

# Pick latest installed build-tools >= 34 and android-35 platform
BUILD_TOOLS="$(ls -1d "${SDK_DIR}/build-tools/"* 2>/dev/null | sort -V | tail -n 1)"
PLATFORM_JAR="${SDK_DIR}/platforms/android-35/android.jar"
if [ ! -f "${PLATFORM_JAR}" ]; then
  PLATFORM_JAR="$(ls -1 "${SDK_DIR}/platforms/"android-*/android.jar 2>/dev/null | sort -V | tail -n 1)"
fi
if [ -z "${BUILD_TOOLS}" ] || [ ! -f "${PLATFORM_JAR}" ]; then
  echo "ERROR: Android build-tools or platform android.jar not found under ${SDK_DIR}" >&2
  exit 1
fi

VERSION_NAME="$(node -p "require('${ROOT_DIR}/version.json').version")"
VERSION_CODE="$(node -p "100 + Number(require('${ROOT_DIR}/version.json').versionCode || 1)")"
OUT_APK="${1:-${ROOT_DIR}/dist/base.apk}"
BUILD_DIR="${ROOT_DIR}/dist/.android-build"
rm -rf "${BUILD_DIR}"
mkdir -p "${BUILD_DIR}/res_compiled" "${BUILD_DIR}/gen" "${BUILD_DIR}/classes" "${BUILD_DIR}/dex" "$(dirname "${OUT_APK}")"

echo "Building SFM Companion APK (version=${VERSION_NAME}, versionCode=${VERSION_CODE})"
echo "  build-tools: ${BUILD_TOOLS}"
echo "  platform:    ${PLATFORM_JAR}"

# 1. Compile XML resources with aapt2
"${BUILD_TOOLS}/aapt2" compile --dir "${SCRIPT_DIR}/res" -o "${BUILD_DIR}/res.zip"

# 2. Link resources + manifest and generate R.java (--replace-version guarantees manifest values never shadow version.json)
"${BUILD_TOOLS}/aapt2" link \
  -I "${PLATFORM_JAR}" \
  --manifest "${SCRIPT_DIR}/AndroidManifest.xml" \
  --replace-version \
  --version-code "${VERSION_CODE}" \
  --version-name "${VERSION_NAME}" \
  --min-sdk-version 21 \
  --target-sdk-version 35 \
  --java "${BUILD_DIR}/gen" \
  -o "${BUILD_DIR}/unsigned.apk" \
  "${BUILD_DIR}/res.zip"

# 3. Compile Java sources
javac --release 11 \
  -classpath "${PLATFORM_JAR}" \
  -d "${BUILD_DIR}/classes" \
  "${BUILD_DIR}/gen/webapp/shenmi/R.java" \
  "${SCRIPT_DIR}/src/webapp/shenmi/MainActivity.java"

# 4. Convert bytecode to DEX via d8
"${BUILD_TOOLS}/d8" \
  --min-api 21 \
  --lib "${PLATFORM_JAR}" \
  --output "${BUILD_DIR}/dex" \
  $(find "${BUILD_DIR}/classes" -name '*.class')

# 5. Add uncompressed classes.dex into APK (optimal for ART on Android 10-16)
(cd "${BUILD_DIR}/dex" && zip -q -0 -u "${BUILD_DIR}/unsigned.apk" classes.dex)

# 6. Align APK
"${BUILD_TOOLS}/zipalign" -f -p 4 "${BUILD_DIR}/unsigned.apk" "${BUILD_DIR}/aligned.apk"

# 7. Sign APK (uses stable GitHub Actions secret keystore if provided, else ephemeral local keystore)
KEYSTORE="${BUILD_DIR}/sfm-release.jks"
KEY_ALIAS="${SFM_KEY_ALIAS:-sfm}"
KEY_PASS="${SFM_KEYSTORE_PASS:-sfm-local-dev-pass}"

if [ -n "${SFM_KEYSTORE_B64:-}" ]; then
  printf '%s' "${SFM_KEYSTORE_B64}" | base64 -d > "${KEYSTORE}"
else
  keytool -genkeypair -v \
    -keystore "${KEYSTORE}" \
    -alias "${KEY_ALIAS}" \
    -keyalg RSA -keysize 2048 -validity 10000 \
    -storepass "${KEY_PASS}" -keypass "${KEY_PASS}" \
    -dname "CN=SFM Community, O=SFM, C=CN" >/dev/null 2>&1
fi

"${BUILD_TOOLS}/apksigner" sign \
  --ks "${KEYSTORE}" \
  --ks-key-alias "${KEY_ALIAS}" \
  --ks-pass "pass:${KEY_PASS}" \
  --key-pass "pass:${KEY_PASS}" \
  --v1-signing-enabled true \
  --v2-signing-enabled true \
  --v3-signing-enabled true \
  --out "${OUT_APK}" \
  "${BUILD_DIR}/aligned.apk"

"${BUILD_TOOLS}/apksigner" verify --verbose "${OUT_APK}" >/dev/null
BADGING="$("${BUILD_TOOLS}/aapt2" dump badging "${OUT_APK}" | head -n 1)"
echo "  badging:     ${BADGING}"
echo "${BADGING}" | grep -qF "versionCode='${VERSION_CODE}'" || { echo "ERROR: APK versionCode mismatch: ${BADGING}" >&2; exit 1; }
echo "${BADGING}" | grep -qF "versionName='${VERSION_NAME}'" || { echo "ERROR: APK versionName mismatch: ${BADGING}" >&2; exit 1; }
rm -rf "${BUILD_DIR}"
echo "Built & signed APK: ${OUT_APK} ($(wc -c < "${OUT_APK}") bytes)"
