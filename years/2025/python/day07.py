from functools import cache


def parse_input(input_data: str) -> list[list[str]]:
    return [list(line) for line in input_data.splitlines()]


def get_start_pos(rows: list[list[str]]) -> tuple[int, int] | None:
    for row_idx in range(len(rows)):
        for col_idx in range(len(rows[0])):
            if rows[row_idx][col_idx] == "S":
                return (row_idx + 1, col_idx)

    return None


def advance_beams(row: list[str], beams: set[int]) -> tuple[set[int], int]:
    next_beams: set[int] = set()
    splits = 0
    for x in beams:
        if row[x] == ".":
            next_beams.add(x)
        elif row[x] == "^":
            next_beams.update((x - 1, x + 1))
            splits += 1
    next_beams.discard(-1)
    next_beams.discard(len(row))
    return next_beams, splits


def get_n_splits(rows: list[list[str]]) -> int:
    start = get_start_pos(rows)
    if start is None:
        raise ValueError("Start position not found, input invalid")

    y, x = start
    beams = {x}
    result = 0
    for row in rows[y:]:
        beams, splits = advance_beams(row, beams)
        result += splits
    return result


def count_paths_from_position(rows: list[list[str]]) -> int:
    @cache
    def count_from(row_idx: int, col_idx: int) -> int:
        # move down until split or grid exit
        while row_idx < len(rows):
            grid_value = rows[row_idx][col_idx]

            # recursive call for both sides of splitter
            if grid_value == "^":
                paths_left = count_from(row_idx + 1, col_idx - 1)
                paths_right = count_from(row_idx + 1, col_idx + 1)
                return paths_left + paths_right

            row_idx += 1

        # exit grid - 1 path done
        return 1

    start = get_start_pos(rows)
    if start is None:
        raise ValueError("Start position not found, input invalid")

    return count_from(start[0], start[1])


def part1(input_data: str) -> None:
    grid = parse_input(input_data)
    result = get_n_splits(grid)
    print(result)


def part2(input_data: str) -> None:
    grid = parse_input(input_data)
    result = count_paths_from_position(grid)
    print(result)
