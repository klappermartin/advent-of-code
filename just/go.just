_run-go $year $day $part="":
    @bash scripts/validate.sh part "$part"
    @go -C "years/$year/go" run "./day$day" {{part}}
