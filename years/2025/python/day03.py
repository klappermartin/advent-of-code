def parse_input(input_data: str) -> list[list[int]]:
    return [[int(x) for x in line] for line in input_data.splitlines()]


def calculate_solution(banks: list[list[int]], battery_sequence_size: int = 2) -> int:
    joltage = 0

    for bank in banks:
        value = 0
        start = 0
        for remaining in range(battery_sequence_size, 0, -1):
            # Pick the earliest maximum that leaves room for the remaining digits.
            digit = max(bank[start : len(bank) - remaining + 1])
            start = bank.index(digit, start) + 1
            value = value * 10 + digit
        joltage += value

    return joltage


def part1(input_data: str) -> None:
    battery_banks = parse_input(input_data)
    result = calculate_solution(battery_banks)
    print(result)


def part2(input_data: str) -> None:
    battery_banks = parse_input(input_data)
    result = calculate_solution(battery_banks, 12)
    print(result)
