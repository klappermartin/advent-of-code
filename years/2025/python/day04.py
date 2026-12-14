from collections import deque

CHECK_POSITIONS = [(-1, -1), (-1, 0), (-1, 1), (0, -1), (0, 1), (1, -1), (1, 0), (1, 1)]


def parse_input(input_data: str) -> list[list[str]]:
    return [list(line) for line in input_data.splitlines()]


def get_neighbor_papers(
    rows: list[list[str]], row_idx: int, col_idx: int, height: int, width: int
) -> list[tuple[int, int]]:
    neighbors: list[tuple[int, int]] = []

    for x, y in CHECK_POSITIONS:
        neighbor_x, neighbor_y = row_idx + x, col_idx + y

        if not (0 <= neighbor_x < height and 0 <= neighbor_y < width):
            continue

        if rows[neighbor_x][neighbor_y] == "@":
            neighbors.append((neighbor_x, neighbor_y))

    return neighbors


def is_movable(rows: list[list[str]], row_idx: int, col_idx: int, height: int, width: int) -> bool:
    return len(get_neighbor_papers(rows, row_idx, col_idx, height, width)) < 4


def movable_papers(rows: list[list[str]], height: int, width: int) -> deque[tuple[int, int]]:
    queue: deque[tuple[int, int]] = deque()

    for row_idx in range(height):
        for col_idx in range(width):
            if rows[row_idx][col_idx] == "@" and is_movable(rows, row_idx, col_idx, height, width):
                queue.append((row_idx, col_idx))

    return queue


def calculate_solution(rows: list[list[str]], single_pass: bool) -> int:
    if not rows:
        return 0
    height, width = len(rows), len(rows[0])
    queue = movable_papers(rows, height, width)
    if single_pass:
        return len(queue)

    return remove_papers(rows, queue, height, width)


def remove_papers(
    rows: list[list[str]], queue: deque[tuple[int, int]], height: int, width: int
) -> int:
    total_removed = 0
    while queue:
        row_idx, col_idx = queue.popleft()

        # skip if has been removed
        if rows[row_idx][col_idx] != "@":
            continue

        neighbors = get_neighbor_papers(rows, row_idx, col_idx, height, width)
        if len(neighbors) >= 4:
            continue

        # move it
        rows[row_idx][col_idx] = "."
        total_removed += 1

        # queue its paper neighbors for checking
        queue.extend(neighbors)

    return total_removed


def part1(input_data: str) -> None:
    rows = parse_input(input_data)
    result = calculate_solution(rows, single_pass=True)
    print(result)


def part2(input_data: str) -> None:
    rows = parse_input(input_data)
    result = calculate_solution(rows, single_pass=False)
    print(result)
