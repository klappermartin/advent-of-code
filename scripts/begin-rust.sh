#!/usr/bin/env bash
set -eu

year=$1
day=$2

if [[ -e "years/$year/rust/src/bin/day$day.rs" ]]; then
    echo 'Solution already exists' >&2
    exit 1
fi

[[ -f "inputs/$year/day$day-test.txt" ]] || just sample "$year" "$day"
[[ -f "inputs/$year/day$day-input.txt" ]] || just download "$year" "$day"
just new "$year" "$day"
just read "$year" "$day"
