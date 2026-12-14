rust year day file part="both": (run year day file part "rust")

_run-rust $year $day $part="":
    @cargo run --quiet -p "aoc$year" --bin "day$day" -- ${part:+"$part"}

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
