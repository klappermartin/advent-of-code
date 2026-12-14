default:
    @just --list

_validate $year $day:
    @case "$year/$day" in 20[0-9][0-9]/0[1-9]|20[0-9][0-9]/1[0-9]|20[0-9][0-9]/2[0-5]) ;; *) echo 'Expected YYYY DD (01–25)' >&2; exit 1 ;; esac

# Create a Rust day offline, including its workspace package if needed.
new $year $day: (_validate year day)
    #!/usr/bin/env bash
    set -eu
    dir="years/$year/rust"
    mkdir -p "$dir/src/bin"
    set -C
    if [[ ! -e "$dir/Cargo.toml" ]]; then
        sed "s/YEAR/$year/" templates/Cargo.toml > "$dir/Cargo.toml"
    fi
    cat templates/day.rs > "$dir/src/bin/day$day.rs"
    cargo metadata --format-version 1 >/dev/null

# Fetch missing files, create the Rust solution and read the puzzle.
begin $year $day: (_validate year day)
    @test ! -e "years/$year/rust/src/bin/day$day.rs" || { echo 'Solution already exists' >&2; exit 1; }
    @test -f "inputs/$year/day$day-test.txt" || just sample "$year" "$day"
    @test -f "inputs/$year/day$day-input.txt" || just download "$year" "$day"
    @just new "$year" "$day"
    @just read "$year" "$day"

# Run one or both parts. Use "both" before an explicit language.
run $year $day $file $part="both" $language="rust": (_validate year day)
    #!/usr/bin/env bash
    set -eu
    case "$part" in
        both|"") set -- ;;
        1|2) set -- "$part" ;;
        *) echo "Expected 1, 2 or both" >&2; exit 1 ;;
    esac
    export AOC_SAMPLE=0
    case "$file" in
        test|test[0-9]) export AOC_SAMPLE=1 ;;
        input) ;;
        *) echo "Expected input or test" >&2; exit 1 ;;
    esac
    exec < "inputs/$year/day$day-$file.txt"
    case "$language" in
        rust) cargo run --quiet -p "aoc$year" --bin "day$day" -- "$@" ;;
        go) cd "years/$year/go"; go run "./day$day" "$@" ;;
        python) python3 "years/$year/python/run.py" "$day" "$@" ;;
        java)
            cd "years/$year/java"
            javac -d target/classes -sourcepath src/main/java src/main/java/com/klapperking/aoc/Runner.java </dev/null
            java -cp target/classes com.klapperking.aoc.Runner "$day" "$@"
            ;;
        *) echo "Unknown language: $language" >&2; exit 1 ;;
    esac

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

fmt:
    cargo fmt --all

lint:
    cargo clippy --workspace --all-targets -- -D warnings

test:
    cargo test --workspace --all-targets

check:
    cargo fmt --all -- --check
    just lint
    just test

check-year $year:
    cargo fmt -p "aoc$year" -- --check
    cargo clippy -p "aoc$year" --all-targets -- -D warnings
    cargo test -p "aoc$year" --all-targets
