def part1(input_data: str) -> None:
    solution = 0
    counter = 50
    for line in input_data.splitlines():
        if line.startswith("L"):
            counter -= int(line.split("L")[1:][0])
        else:
            counter += int(line.split("R")[1:][0])

        counter = counter % 100

        if counter == 0:
            solution += 1

    print(solution)


def part2(input_data: str) -> None:
    total_zeros = 0
    dial_position = 50
    for line in input_data.splitlines():
        direction = -1 if line.startswith("L") else 1
        distance = int(line[1:])
        # Measure from zero in the direction of travel so each wrap counts one hit.
        offset = (direction * dial_position) % 100
        total_zeros += (offset + distance) // 100
        dial_position = (dial_position + direction * distance) % 100

    print(total_zeros)
