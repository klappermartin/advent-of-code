import math


def parse_input(input_data: str) -> tuple[list[tuple[int, ...]], list[str]]:
    lines = input_data.splitlines()

    num_lines = lines[:-1]
    nums = [[int(x.strip()) for x in line.split(" ") if x] for line in num_lines]
    operations = [x.strip() for x in lines[-1].split(" ") if x]

    numbers: list[tuple[int, ...]] = list(zip(*nums, strict=True))

    return (numbers, operations)


def parse_input_p2(input_data: str) -> tuple[list[tuple[int, ...]], list[str]]:
    lines = input_data.splitlines()
    operations = [x.strip() for x in lines[-1].split(" ") if x]
    num_lines = lines[:-1]

    helper_nums = [[int(x.strip()) for x in line.split(" ") if x] for line in num_lines]

    parsed_matrix: list[list[list[str]]] = []

    start_idx = 0
    start_idx_ops = 0
    while start_idx_ops < len(operations):
        max_len = 0

        # for each line, get the number at the idx
        for line in helper_nums:
            num = line[start_idx_ops]
            max_len = max(len(str(num)), max_len)

        processed_nums: list[list[str]] = []

        for line in num_lines:
            candidate = line[start_idx : start_idx + max_len]

            processed: list[str] = []

            for el in candidate:
                if el == " ":
                    processed.append("")
                else:
                    processed.append(el)

            processed_nums.append(processed)

        start_idx += max_len + 1
        start_idx_ops += 1

        parsed_matrix.append(processed_nums)

    finished = [
        tuple(int("".join(x)) for x in zip(*matrix, strict=False)) for matrix in parsed_matrix
    ]

    return (finished, operations)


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
