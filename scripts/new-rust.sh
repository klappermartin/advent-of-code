#!/usr/bin/env bash
set -euC

year=$1
day=$2
dir="years/$year/rust"

mkdir -p "$dir/src/bin"
if [[ ! -e "$dir/Cargo.toml" ]]; then
    sed "s/YEAR/$year/" templates/Cargo.toml > "$dir/Cargo.toml"
fi
cat templates/day.rs > "$dir/src/bin/day$day.rs"
cargo metadata --format-version 1 >/dev/null
