#!/bin/sh
# SPDX-License-Identifier: Apache-2.0
# Run from the repository root after building ./weasel.
set -eu

weasel="$PWD/weasel"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/caller" "$tmp/project/sub" "$tmp/project/.git"
touch "$tmp/project/LICENSE" "$tmp/caller/outside.txt" "$tmp/project/root.txt" "$tmp/project/sub/inside.txt"

cd "$tmp/caller"
output=$("$weasel" -a -d . ../project)
echo "$output" | grep -F root.txt
echo "$output" | grep -F inside.txt
if echo "$output" | grep -F outside.txt; then
    exit 1
fi

check_subdir() {
    output=$("$weasel" -a "$@")
    echo "$output" | grep -F inside.txt
    if echo "$output" | grep -E "root[.]txt|outside[.]txt"; then
        exit 1
    fi
}

check_subdir -d sub ../project
check_subdir -d "$tmp/project/sub" ../project

# Without an explicit project, -d stays relative to the caller.
cd ../project/sub
check_subdir -d .
