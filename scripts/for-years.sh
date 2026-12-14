#!/usr/bin/env bash
set -eu

language=$1
shift

for project in years/*/"$language"; do
    (cd "$project" && "$@")
done
