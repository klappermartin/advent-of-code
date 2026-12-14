_run-go $year $day $part="":
    @bash scripts/validate.sh part "$part"
    @go -C "years/$year/go" run "./day$day" {{part}}

fmt-go:
    bash scripts/for-years.sh go golangci-lint fmt ./...

check-go:
    bash scripts/for-years.sh go golangci-lint run ./...
    bash scripts/for-years.sh go go test -vet=all ./...
