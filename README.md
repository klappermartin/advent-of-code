# Advent of Code

Working through 2015–2026 in Rust, alongside earlier solutions in Java, Go
and Python. Each implementation lives in `years/<year>/<language>/`.

| Year | Rust | Java | Go | Python |
| --- | --- | --- | --- | --- |
| 2015–2022 | — | — | — | — |
| 2023 | — | [01–17](years/2023/java) | — | — |
| 2024 | — | — | [01–20](years/2024/go) | — |
| 2025 | — | — | — | [01–11](years/2025/python) |
| 2026 | [01–12](years/2026/rust) | — | — | — |

Ranges show days with source code, including unfinished attempts. Some days
have only one part; request it explicitly, e.g. `just python 2025 10 test 1`.

## Start a Rust puzzle

Enter `devenv shell` at the repository root or use `direnv allow`. Run `just`
to list the recipes. Use a four-digit year and a two-digit day.

On puzzle days (December 1–12 in 2026), omit all arguments to use today's
puzzle in `America/New_York`, where puzzles unlock at midnight.

```sh
just begin   # fetch missing files, scaffold Rust and show today's puzzle
just run     # run both Rust parts on today's sample
just submit  # run Rust part 1 on today's personal input and submit the answer
```

For an existing solution, use `just lang=python run` or `just lang=python submit`
to select a language (`rust`, `go`, `python`, `java`). `begin` only scaffolds Rust.

For another puzzle or outside the event, specify the year and day:

```sh
just begin 2015 01        # fetch missing files, scaffold Rust and show the puzzle
just run 2015 01 test     # both parts on the sample
just run 2015 01 input 1  # only part 1 on personal input
just submit 2015 01 1     # run part 1 again and submit its answer
```

For offline scaffolding use `just new 2015 01` instead of `begin`. Both create
the year's Cargo package if needed and refuse to overwrite a solution.
Edit `years/2015/rust/src/bin/day01.rs`. The shared [runner](crates/aoc/src/lib.rs)
calls `part1` and `part2` with the same input.

## Format and check

`just check` runs all four checks without rewriting source files. `just fmt`
formats all languages. To target one language, use `just check-go`,
`just fmt-python`, etc.

| Command | Checks |
| --- | --- |
| `just check-rust` | rustfmt, Clippy with warnings denied, workspace tests |
| `just check-go` | gofumpt with extra rules, goimports, golangci-lint with all Govet and Staticcheck checks, Go tests with `-vet=all` |
| `just check-java` | google-java-format, Java 21 compilation with warnings as errors, Error Prone, NullAway, SpotBugs and PMD |
| `just check-python` | Ruff formatting and linting, Refurb, strict BasedPyright, Vulture at 100% confidence, Radon complexity report (B and above) |

Radon reports complexity without enforcing a threshold. `just check-year 2026`
checks a single Rust package.

## Run another language

The default `devenv shell` provides all four language toolchains.

```sh
just java 2023 01 test
just go 2024 01 input 2
just python 2025 01 test 1
just rust 2026 01 test
```

Use `just LANGUAGE YEAR DAY FILE [PART]` for any language. Omit the part
to run both. `just run YEAR DAY FILE [PART] [LANGUAGE]` still defaults to
`both` and `rust`.

The root [justfile](justfile) handles validation and input selection.
Each language's [recipe file](just/) defines how to launch a day.
Each language has one runner shared by all years. It reads stdin, handles
the optional `1` or `2` argument and prints one returned answer per line.
Send diagnostics to stderr. `just submit`
also accepts a language after the part.

For Go, follow [day 01](years/2024/go/day01.go): start `go/dayDD.go` with
`//go:build ignore` and give it its own `main` calling `aoc.Run(solve)`.
Import the [runner](runners/go/aoc/run.go) as `"aoc/runners/go/aoc"` from
the root Go module. `solve` takes an `io.Reader` and a `part2` flag and
returns the answer. Each day is run and checked separately.

For Python, add `python/dayDD.py` with `part1` and `part2` functions.
The [runner](runners/python/run.py) passes each the full input string.

For Java, add `java/src/main/java/DayDD.java` with no package declaration.
Follow [day 01](years/2023/java/src/main/java/Day01.java): `main` calls
`Runner.run(args, DayDD::part1, DayDD::part2)`. Each part takes the input
as a string and returns an answer for the [runner](runners/java/Runner.java)
to print. Keep day-specific types inside the day's class. Only the requested
day and its dependencies are compiled.

## Shared inputs

All languages use the same local, gitignored files. `AOC_SAMPLE` is `1`
for `test` or `test0`–`test9` and `0` for `input`.

```sh
just read 2015 01      # display the puzzle
just download 2015 01  # inputs/2015/day01-input.txt
just sample 2015 01    # inputs/2015/day01-test.txt
just sample 2015 01 2  # replace the sample with the second code block
```

The [extractor](crates/aoc/examples/sample.rs) counts Markdown code blocks
in page order. If the example is in the prose, save it manually. To keep
an additional example, save `inputs/2015/day01-test2.txt` and use
`just run 2015 01 test2`.

The SecretSpec project is still named `aoc2026` to reuse existing keyring entries.

## Session token setup

`just read`, `just download`, `just sample`, and `just submit` use [SecretSpec](https://secretspec.dev/)
to pass your session cookie to `aoc`. Running solutions on local inputs and
running `just check` work without a cookie or network access.

**macOS or Linux desktop:** Log in to [Advent of Code](https://adventofcode.com/)
and find the site's `session` cookie in your browser's developer tools. From
the repository root, run:

```sh
secretspec set ADVENT_OF_CODE_SESSION --provider keyring
```

Paste only the cookie value (without `session=`) at the prompt. SecretSpec
stores it in macOS Keychain or, on Linux, in a running, unlocked Secret Service
keyring such as GNOME Keyring. Then use `just download 2015 01` as usual. To replace
an expired cookie, run the same `secretspec set` command again.

**Headless Linux or CI:** Supply `ADVENT_OF_CODE_SESSION` as an environment
variable from your secret store and select the `env` provider:

```sh
SECRETSPEC_PROVIDER=env just download 2015 01
```

The same override works for `just read`, `just sample`, and `just submit`.
