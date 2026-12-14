_run-go $year $day $part="":
    @bash scripts/validate.sh part "$part"
    @go -C "years/$year/go" run "day$day.go" {{part}}

fmt-go:
    golangci-lint fmt ./runners/go/...
    bash scripts/for-years.sh go bash -c 'golangci-lint fmt day??.go'

check-go:
    for target in ./runners/go/... years/*/go/day??.go; do golangci-lint run "$target"; go test -vet=all "$target"; done
