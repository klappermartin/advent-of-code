default:
    @just --list

import 'just/rust.just'
import 'just/go.just'
import 'just/python.just'
import 'just/java.just'

# AoC unlocks at midnight Eastern. Since 2025 the event lasts 12 days.
today := `TZ=America/New_York date +%Y-%m-%d`
today_year := replace_regex(today, '-.*', '')
today_day := replace_regex(today, '^.*-', '')
event_days := if today_year =~ '^20(1[5-9]|2[0-4])$' { '0[1-9]|1[0-9]|2[0-5]' } else { '0[1-9]|1[0-2]' }
puzzle_day := if today =~ ('-12-(' + event_days + ')$') { today_day } else { "" }
lang := "rust"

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

# Run a puzzle (default: today's Rust sample, both parts).
run $year=today_year $day=puzzle_day $file="test" $part="both" $language=lang:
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

# Submit an answer (default: today's Rust part 1).
submit $year=today_year $day=puzzle_day $part="1" $language=lang: (_validate year day)
    @bash scripts/submit.sh "$year" "$day" "$part" "$language"
