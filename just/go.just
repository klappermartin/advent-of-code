_run-go $year $day $part="":
    @bash scripts/validate.sh part "$part"
    @go -C "years/$year/go" run "day$day.go" {{part}}

fmt-go:
    bash scripts/for-years.sh go bash -c 'golangci-lint fmt day??.go ./internal/...'

check-go:
    bash scripts/for-years.sh go bash -ec 'for target in ./internal/... day??.go; do golangci-lint run "$target"; go test -vet=all "$target"; done'
