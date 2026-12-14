go year day file part="both": (run year day file part "go")

_run-go $year $day $part="":
    @cd "years/$year/go" && go run "./day$day" ${part:+"$part"}
