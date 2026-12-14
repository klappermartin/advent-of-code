_run-rust $year $day $part="":
    @bash scripts/validate.sh part "$part"
    @cargo run --quiet -p "aoc$year" --bin "day$day" -- {{part}}

# Create a Rust day offline, including its workspace package if needed.
new $year $day:
    @bash scripts/validate.sh puzzle "$year" "$day"
    @bash scripts/new-rust.sh "$year" "$day"

# Fetch missing files, create the Rust solution and read the puzzle (default: today).
begin $year=today_year $day=puzzle_day $language=lang:
    @test "$language" = rust || { echo 'begin only supports Rust scaffolding' >&2; exit 1; }
    @bash scripts/validate.sh puzzle "$year" "$day"
    @bash scripts/begin-rust.sh "$year" "$day"

fmt-rust:
    cargo fmt --all

lint:
    cargo clippy --workspace --all-targets -- -D warnings

test:
    cargo test --workspace --all-targets

check-rust:
    cargo fmt --all -- --check
    just lint
    just test

check-year $year:
    cargo fmt -p "aoc$year" -- --check
    cargo clippy -p "aoc$year" --all-targets -- -D warnings
    cargo test -p "aoc$year" --all-targets
