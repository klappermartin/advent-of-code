#!/usr/bin/env bash
set -eu

fail() {
    echo "$1" >&2
    exit 1
}

mode=$1
shift

if [[ $mode == part ]]; then
    [[ $1 =~ ^[12]?$ ]] || fail 'Expected part 1 or 2, or no part'
    exit 0
fi

[[ $1 =~ ^20[0-9]{2}$ ]] || fail 'Expected a four-digit year (2000–2099)'
[[ -n $2 ]] || fail 'No Advent of Code puzzle today (Eastern time). Specify YEAR DAY explicitly.'
[[ $2 =~ ^(0[1-9]|1[0-9]|2[0-5])$ ]] || fail 'Expected a two-digit day (01–25)'

if [[ $mode == run ]]; then
    [[ $3 =~ ^(input|test[0-9]?)$ ]] || fail 'Expected input, test or test0–test9'
    [[ $4 == both || $4 =~ ^[12]?$ ]] || fail 'Expected 1, 2 or both'
    [[ $5 =~ ^(rust|go|python|java)$ ]] || fail "Unknown language: $5"
fi
