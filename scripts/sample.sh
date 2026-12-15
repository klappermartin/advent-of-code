#!/usr/bin/env bash
set -eu

year=$1
day=$2
block=$3

mkdir -p "inputs/$year" target
work=$(mktemp -d target/sample.XXXXXX)
trap 'rm -rf "$work"' EXIT

secretspec run --reason "Fetch puzzle statement for sample extraction" -- \
    aoc download --year "$year" --day "$day" --puzzle-only --overwrite --puzzle-file "$work/puzzle.md"
cargo run --quiet -p aoc --example sample -- "$block" < "$work/puzzle.md" > "$work/sample.txt"
dest="inputs/$year/day$day-test.txt"
if [[ -s "$work/sample.txt" ]]; then
    mv "$work/sample.txt" "$dest"
else
    echo "No sample found in code block $block. Save the sample manually to $dest."
fi
