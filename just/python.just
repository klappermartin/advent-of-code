python year day file part="both": (run year day file part "python")

_run-python $year $day $part="":
    @python3 "years/$year/python/run.py" "$day" ${part:+"$part"}
