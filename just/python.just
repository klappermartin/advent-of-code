_run-python $year $day $part="":
    @bash scripts/validate.sh part "$part"
    @python3 "years/$year/python/run.py" "$day" {{part}}

fmt-python:
    ruff format years/*/python

check-python:
    ruff format --check years/*/python
    ruff check years/*/python
    bash scripts/for-years.sh python refurb --python-version 3.13 . -- --explicit-package-bases
    basedpyright --warnings
    vulture years/*/python --min-confidence 100
    radon cc --min B --show-complexity years/*/python
