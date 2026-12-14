def parse_input(input_data: str) -> list[tuple[int, int]]:
    result: list[tuple[int, int]] = []
    for line in input_data.splitlines():
        x, y = map(int, line.split(","))
        result.append((x, y))
    return result


def compress_coordinates(red_tiles: list[tuple[int, int]]) -> list[tuple[int, int]]:
    # sort all x and y ascending
    if not red_tiles:
        return []
    xs, ys = zip(*red_tiles, strict=True)

    # map original position values to their compressed counterparts
    x_map = {x: i for i, x in enumerate(sorted(set(xs)))}
    y_map = {y: i for i, y in enumerate(sorted(set(ys)))}

    # for original order, "replace" coordinates with the compressed equivalent
    return [(x_map[x], y_map[y]) for x, y in red_tiles]


def point_in_polygon(point: tuple[int, int], polygon: list[tuple[int, int]]) -> bool:
    x, y = point
    inside = False

    # check all edges of polygon for intersection
    for i, (p2x, p2y) in enumerate(polygon):
        p1x, p1y = polygon[i - 1]
        # A half-open interval excludes horizontal edges and avoids double-counting vertices.
        if not min(p1y, p2y) < y <= max(p1y, p2y):
            continue

        # get intersection x of horizontal ray and edge
        intersection_point = (y - p1y) * (p2x - p1x) / (p2y - p1y) + p1x

        # if intersecting, increase "intersection counter" by one
        if x <= intersection_point:
            inside = not inside

    return inside


def build_edge_tiles(red_tiles: list[tuple[int, int]]) -> set[tuple[int, int]]:
    # Build edge tiles
    edge_tiles: set[tuple[int, int]] = set()
    for i in range(len(red_tiles)):
        x1, y1 = red_tiles[i]
        # account for last edge wrapping around
        x2, y2 = red_tiles[(i + 1) % len(red_tiles)]

        if x1 == x2:
            # add vertical line
            edge_tiles.update((x1, y) for y in range(min(y1, y2), max(y1, y2) + 1))
        else:
            # add horizontal
            edge_tiles.update((x, y1) for x in range(min(x1, x2), max(x1, x2) + 1))

    return edge_tiles


def build_green_tiles(red_tiles: list[tuple[int, int]]) -> set[tuple[int, int]]:
    tiles = build_edge_tiles(red_tiles)
    xs, ys = zip(*red_tiles, strict=True)
    for x in range(min(xs), max(xs) + 1):
        for y in range(min(ys), max(ys) + 1):
            point = (x, y)
            if point not in tiles and point_in_polygon(point, red_tiles):
                tiles.add(point)

    return tiles


def calc_area(pos1: tuple[int, int], pos2: tuple[int, int]) -> int:
    return (abs(pos2[0] - pos1[0]) + 1) * (abs(pos2[1] - pos1[1]) + 1)


def is_rectangle_valid(
    pos1: tuple[int, int],
    pos2: tuple[int, int],
    valid_tiles: set[tuple[int, int]],
) -> bool:
    x1, x2 = sorted((pos1[0], pos2[0]))
    y1, y2 = sorted((pos1[1], pos2[1]))

    horizontal = (valid_tiles.issuperset(((x, y1), (x, y2))) for x in range(x1, x2 + 1))
    vertical = (valid_tiles.issuperset(((x1, y), (x2, y))) for y in range(y1, y2 + 1))
    return all(horizontal) and all(vertical)


def find_largest_area_rectangle(positions: list[tuple[int, int]]) -> int:
    max_area = 0
    for i in range(len(positions)):
        for j in range(i + 1, len(positions)):
            area = calc_area(positions[i], positions[j])
            max_area = max(max_area, area)
    return max_area


def find_largest_area_rectangle_with_green_tiles(
    red_tiles: list[tuple[int, int]],
) -> int:
    compressed_tiles = compress_coordinates(red_tiles)

    green_tiles = build_green_tiles(compressed_tiles)
    red_set = set(compressed_tiles)
    valid_tiles = red_set | green_tiles

    # for each rectangle combination, get the area and its compressed coordinates
    pairs: list[tuple[int, tuple[int, int], tuple[int, int]]] = []
    for i in range(len(red_tiles)):
        for j in range(i + 1, len(red_tiles)):
            area = calc_area(red_tiles[i], red_tiles[j])

            pairs.append((area, compressed_tiles[i], compressed_tiles[j]))

    # sort descending by area
    pairs.sort(reverse=True)

    # check rectangles to find largest
    for area, pos1, pos2 in pairs:
        if is_rectangle_valid(pos1, pos2, valid_tiles):
            return area

    return 0


def part1(input_data: str) -> None:
    red_tiles = parse_input(input_data)
    result = find_largest_area_rectangle(red_tiles)
    print(result)


def part2(input_data: str) -> None:
    red_tiles = parse_input(input_data)
    result = find_largest_area_rectangle_with_green_tiles(red_tiles)
    print(result)
