import math


def parse_input(input_data: str) -> tuple[list[tuple[int, ...]], list[str]]:
    lines = input_data.splitlines()

    num_lines = lines[:-1]
    nums = [[int(x) for x in line.split()] for line in num_lines]
    operations = lines[-1].split()

    numbers: list[tuple[int, ...]] = list(zip(*nums, strict=True))

    return (numbers, operations)


def parse_input_p2(input_data: str) -> tuple[list[tuple[int, ...]], list[str]]:
    lines = input_data.splitlines()
    operations = lines[-1].split()
    num_lines = lines[:-1]
    # Pad with a final separator so the last problem ends like every other one.
    width = max(map(len, num_lines)) + 1
    columns = zip(*(line.ljust(width) for line in num_lines), strict=True)
    numbers: list[tuple[int, ...]] = []
    current: list[int] = []
    # Each blank column separates two problems.
    for column in columns:
        digits = "".join(column).replace(" ", "")
        if digits:
            current.append(int(digits))
        elif current:
            numbers.append(tuple(current))
            current.clear()
    return numbers, operations


def get_results(nums: list[tuple[int, ...]], operations: list[str]) -> int:
    result = 0

    for i in range(len(operations)):
        numbers = nums[i]
        operation = operations[i]

        if operation == "+":
            result += sum(numbers)
        elif operation == "*":
            result += math.prod(numbers)

    return result


def prepare_p2(nums: list[tuple[int, ...]]) -> list[tuple[int, ...]]:
    combinations: list[tuple[int, ...]] = []

    for maths in nums:
        transformed: list[str] = []
        max_length = 0

        for num in maths:
            max_length = max(len(str(num)), max_length)

        for num in maths:
            transformed_num = str(num) + "0" * (max_length - len(str(num)))
            transformed.append(transformed_num)

        mega_mind = tuple(int("".join(position)) for position in zip(*transformed, strict=False))

        combinations.append(mega_mind)

    return combinations


def part1(input_data: str) -> None:
    nums, operations = parse_input(input_data)
    result = get_results(nums, operations)
    print(result)


def part2(input_data: str) -> None:
    nums, operations = parse_input_p2(input_data)
    result = get_results(nums, operations)
    print(result)
