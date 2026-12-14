#!/usr/bin/env bash
set -eu

year=$1
day=$2
part=$3
language=$4

if [[ "$part" != 1 && "$part" != 2 ]]; then
    echo 'Expected part 1 or 2' >&2
    exit 1
fi

answer=$(just run "$year" "$day" input "$part" "$language")
if [[ -z "$answer" || "$answer" == *$'\n'* ]]; then
    echo 'Expected one answer' >&2
    exit 1
fi
secretspec run --reason "Submit puzzle answer" -- \
    aoc submit --year "$year" --day "$day" -- "$part" "$answer"
