#!/usr/bin/env bash
# Gera o APK de teste (debug). Uso: dist/android/build-apk.sh [arm64-v8a] [x86_64]
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
sdk="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-$HOME/Android/Sdk}}"
ndk="$sdk/ndk/${NDK_VERSION:-28.2.13676358}"
bin="$ndk/toolchains/llvm/prebuilt/linux-x86_64/bin"
api=26 # igual ao minSdk de app/build.gradle

fail() { echo "Erro: $*" >&2; exit 1; }
command -v go >/dev/null || fail "Go não encontrado."
[[ -d "$sdk" ]] || fail "SDK Android não encontrado em $sdk. Defina ANDROID_HOME."
[[ -d "$bin" ]] || fail "NDK não encontrado em $ndk. Instale pelo SDK Manager ou defina NDK_VERSION."
if [[ -z "${JAVA_HOME:-}" ]] && ! command -v java >/dev/null; then
    # Sem Java no sistema, usa o que vem com o Android Studio.
    for jbr in /snap/android-studio/current/jbr /opt/android-studio/jbr "$HOME/android-studio/jbr"; do
        if [[ -x "$jbr/bin/java" ]]; then export JAVA_HOME="$jbr"; break; fi
    done
    [[ -n "${JAVA_HOME:-}" ]] || fail "Java não encontrado. Defina JAVA_HOME (JDK 17 ou mais novo)."
fi
export ANDROID_HOME="$sdk"

(($#)) || set -- arm64-v8a
libs="$here/app/src/main/jniLibs"
rm -rf "$libs"
for abi in "$@"; do
    case "$abi" in
        arm64-v8a) goarch=arm64 triple=aarch64-linux-android ;;
        x86_64) goarch=amd64 triple=x86_64-linux-android ;;
        *) fail "ABI não suportada: $abi" ;;
    esac
    echo "Compilando o servidor para $abi..."
    mkdir -p "$libs/$abi"
    (cd "$root" && CGO_ENABLED=1 GOOS=android GOARCH="$goarch" CC="$bin/$triple$api-clang" \
        go build -trimpath -tags nogui,sqlite_omit_load_extension -ldflags="-s -w" \
        -o "$libs/$abi/libjwstudy.so" .)
done

(cd "$here" && ./gradlew --no-daemon assembleDebug)
mkdir -p "$root/build/apk"
cp "$here/app/build/outputs/apk/debug/app-debug.apk" "$root/build/apk/jwstudy-debug.apk"
echo "Pronto: build/apk/jwstudy-debug.apk"
