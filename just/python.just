_run-python $year $day $part="":
    @bash scripts/validate.sh part "$part"
    @PYTHONPATH="years/$year/python" python3 runners/python/run.py "$day" {{part}}

fmt-python:
    ruff format runners/python years/*/python

check-python:
    ruff format --check runners/python years/*/python
    ruff check runners/python years/*/python
    refurb --python-version 3.13 runners/python
    bash scripts/for-years.sh python refurb --python-version 3.13 . -- --explicit-package-bases
    basedpyright --warnings
    vulture runners/python years/*/python --min-confidence 100
    radon cc --min B --show-complexity runners/python years/*/python
