_run-python $year $day $part="":
    @bash scripts/validate.sh part "$part"
    @python3 "years/$year/python/run.py" "$day" {{part}}
