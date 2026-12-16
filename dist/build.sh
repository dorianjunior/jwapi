#!/bin/bash
set -e

# This script should not be verbose.
# Simply telling what it is doing is enough.
GITVERSION="+git"$(date +%Y%m%d%H%M)"."$(git log -n 1 | tr " " "\n" | head -2 | tail -1 | head -c 7)
function ok {
    echo "OK"
}

root=$(dirname $0)
cd "$root"
root=$(pwd)
vcode="2026.12.0"
echo "Building JW Study - version: $vcode";
cd ..
mkdir -p build/
goprodbuilds=$(pwd)"/build/"

goprod \
    -combo="linux/arm;linux/386;linux/arm64;linux/amd64;windows/amd64;windows/386" \
    -binname="jwstudy-browser" \
    -tags="guibrowser" \
    -version="$vcode"
goprod \
    -combo="linux/arm;linux/386;linux/arm64;linux/amd64;windows/amd64;windows/386" \
    -binname="jwstudy-lorca" \
    -tags="guilorca" \
    -version="$vcode"
goprod \
    -combo="linux/arm;linux/386;linux/arm64;linux/amd64;windows/amd64;windows/386" \
    -binname="jwstudy-nogui" \
    -tags="nogui" \
    -version="$vcode"
    
    
echo "/ ubtouch builds - daemon (custom location)"
echo -n -e "|- bin/jwstudy_ubtouch_arm64......"
goprod \
    -combo="linux/arm;linux/arm64;linux/amd64" \
    -binname="jwstudy-ubtouch" \
    -version="$vcode" \
    -ldflags="-X main.dataDir=/home/phablet/.local/share/jwstudy.anon -X github.com/dorianjunior/jwapi/webui.SPort=8080" \
    -package=false \
    -tags="nogui"

echo "===== Packaging"
echo "/ Packaging for Ubuntu Touch"
mkdir -p $goprodbuilds/click
for arch in arm64 arm amd64
do
    echo -n -e "|- bin/jwstudy_$arch.click............" | head -c 34
    cd $goprodbuilds
    cp ../dist/ubtouch ubtouch-$arch -r
    cd $goprodbuilds/ubtouch-$arch/
    clickable clean
    cp "$goprodbuilds/bin/jwstudy-ubtouch_linux_$arch" $(find . -name jwlib.bin)
    chmod +x $(find . -name jwlib.bin)
    sed -i 's/BUILD_VERSION_CODE/'$vcode'/g' manifest.json.in
    archC=$arch
    if [[ "$arch" == "arm" ]];
    then
        archC="armhf"
    fi
    clickable build --arch=$archC
    cp build/*/app/*.click $goprodbuilds/click/jwstudy_$arch.click
    ok
done
echo "\_ DONE"
if [[ "X$SKIPANDROID" == "X" ]];
then
    echo "/ Packaging for android"
    "$root/android/build-apk.sh"
fi
echo "DONE! Everything is inside build/"
