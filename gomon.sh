#!/bin/bash
set -eu
child=
stop_child() {
    if [[ -n "$child" ]]; then
        kill "$child" 2>/dev/null || true
        wait "$child" || true
        child=
    fi
}
trap stop_child EXIT
mkdir -p build
while true; do
    if go build -tags sqlite_omit_load_extension -o build/jwstudy .; then
        build/jwstudy &
        child=$!
    fi
    inotifywait -r -e close_write,create,delete --include '\.(go|html|js|css)$' .
    stop_child
done
