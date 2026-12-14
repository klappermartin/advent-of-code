default:
    @just --list

import 'just/rust.just'
import 'just/go.just'
import 'just/python.just'
import 'just/java.just'

# Check every language without rewriting sources.
check: check-rust check-go check-java check-python

# Format every language.
fmt: fmt-rust fmt-go fmt-java fmt-python

_validate $year $day:
    @bash scripts/validate.sh puzzle "$year" "$day"

rust year day file part="both": (run year day file part "rust")
go year day file part="both": (run year day file part "go")
python year day file part="both": (run year day file part "python")
java year day file part="both": (run year day file part "java")

# Run a puzzle (Rust by default).
run $year $day $file $part="both" $language="rust":
    @bash scripts/validate.sh run "$year" "$day" "$file" "$part" "$language"
    @AOC_SAMPLE={{if file == "input" { "0" } else { "1" }}} \
        just "_run-$language" "$year" "$day" {{if part == "both" { "" } else { part }}} \
        < "inputs/$year/day$day-$file.txt"

read $year $day: (_validate year day)
    @secretspec run --reason "Read puzzle statement" -- aoc read --year "$year" --day "$day"

download $year $day: (_validate year day)
    @mkdir -p "inputs/$year"
    @secretspec run --reason "Download puzzle input" -- aoc download --year "$year" --day "$day" --input-only --overwrite --input-file "inputs/$year/day$day-input.txt"

# Extract a sample by 1-based Markdown code block number.
sample $year $day $block="1": (_validate year day)
    @bash scripts/sample.sh "$year" "$day" "$block"

submit $year $day $part $language="rust": (_validate year day)
    @bash scripts/submit.sh "$year" "$day" "$part" "$language"
