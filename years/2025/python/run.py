import argparse
import sys
from importlib import import_module


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("day", type=int)
    parser.add_argument("part", nargs="?", choices=["1", "2"])
    args = parser.parse_args()
    solution = import_module(f"day{args.day:02}.solution")
    data = sys.stdin.read()
    for part in [args.part] if args.part else ["1", "2"]:
        solve = getattr(solution, f"part{part}", None)
        if solve is None:
            parser.error(f"day {args.day} part {part} is not implemented")
        solve(data)


if __name__ == "__main__":
    main()
