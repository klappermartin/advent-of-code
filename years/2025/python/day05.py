from operator import itemgetter


def parse_input(input_data: str) -> tuple[list[tuple[int, int]], list[int]]:
    ranges: list[tuple[int, int]] = []
    ids: list[int] = []

    parse_ranges = True
    for line in input_data.splitlines():
        if line == "":
            parse_ranges = False
            continue

        if parse_ranges:
            start, end = [int(x) for x in line.split("-")]
            ranges.append((start, end))
        else:
            ids.append(int(line))

    return (ranges, ids)


def find_fresh_ingredients_in_ranges(ranges: list[tuple[int, int]], ids: list[int]) -> int:
    fresh_count = 0

    for id in ids:
        for low, high in ranges:
            if id >= low and id <= high:
                fresh_count += 1
                break

    return fresh_count


def solve_part2(ranges: list[tuple[int, int]]) -> int:
    sorted_ranges = sorted(ranges, key=itemgetter(0))

    if not sorted_ranges:
        return 0

    result = 0
    prev_low, prev_high = sorted_ranges[0]
    for low, high in sorted_ranges[1:]:
        if low <= prev_high:
            prev_high = max(prev_high, high)
        else:
            result += prev_high - prev_low + 1
            prev_low, prev_high = low, high

    return result + prev_high - prev_low + 1


def part1(input_data: str) -> None:
    ranges, ids = parse_input(input_data)
    result = find_fresh_ingredients_in_ranges(ranges, ids)
    print(result)


def part2(input_data: str) -> None:
    ranges, _ = parse_input(input_data)
    result = solve_part2(ranges)
    print(result)
