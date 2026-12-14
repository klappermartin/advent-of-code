default:
    @just --list

import 'just/rust.just'
import 'just/go.just'
import 'just/python.just'
import 'just/java.just'

_validate $year $day:
    @case "$year/$day" in 20[0-9][0-9]/0[1-9]|20[0-9][0-9]/1[0-9]|20[0-9][0-9]/2[0-5]) ;; *) echo 'Expected YYYY DD (01–25)' >&2; exit 1 ;; esac

# Run a puzzle (Rust by default).
run $year $day $file $part="both" $language="rust": (_validate year day)
    #!/usr/bin/env bash
    set -eu
    case "$part" in
        both|"") part="" ;;
        1|2) ;;
        *) echo "Expected 1, 2 or both" >&2; exit 1 ;;
    esac
    export AOC_SAMPLE=0
    case "$file" in
        test|test[0-9]) export AOC_SAMPLE=1 ;;
        input) ;;
        *) echo "Expected input or test" >&2; exit 1 ;;
    esac
    case "$language" in
        rust|go|python|java) ;;
        *) echo "Unknown language: $language" >&2; exit 1 ;;
    esac
    exec just "_run-$language" "$year" "$day" "$part" < "inputs/$year/day$day-$file.txt"

read $year $day: (_validate year day)
    @secretspec run --reason "Read puzzle statement" -- aoc read --year "$year" --day "$day"

download $year $day: (_validate year day)
    @mkdir -p "inputs/$year"
    @secretspec run --reason "Download puzzle input" -- aoc download --year "$year" --day "$day" --input-only --overwrite --input-file "inputs/$year/day$day-input.txt"

# Extract a sample by 1-based Markdown code block number.
sample $year $day $block="1": (_validate year day)
    #!/usr/bin/env bash
    set -eu
    mkdir -p "inputs/$year" target
    work=$(mktemp -d target/sample.XXXXXX)
    trap 'rm -rf "$work"' EXIT
    secretspec run --reason "Fetch puzzle statement for sample extraction" -- \
        aoc download --year "$year" --day "$day" --puzzle-only --overwrite --puzzle-file "$work/puzzle.md"
    cargo run --quiet -p aoc --example sample -- "$block" < "$work/puzzle.md" > "$work/sample.txt"
    mv "$work/sample.txt" "inputs/$year/day$day-test.txt"

submit $year $day $part $language="rust": (_validate year day)
    #!/usr/bin/env bash
    set -eu
    [[ "$part" == 1 || "$part" == 2 ]]
    answer=$(just run "$year" "$day" input "$part" "$language")
    [[ -n "$answer" && "$answer" != *$'\n'* ]] || { echo "Expected one answer" >&2; exit 1; }
    secretspec run --reason "Submit puzzle answer" -- aoc submit --year "$year" --day "$day" -- "$part" "$answer"
