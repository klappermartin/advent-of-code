use std::collections::HashSet;

const fn parse_instruction(ch: u8) -> Result<(i32, i32), &'static str> {
    match ch {
        b'>' => Ok((1, 0)),
        b'<' => Ok((-1, 0)),
        b'v' => Ok((0, -1)),
        b'^' => Ok((0, 1)),
        _ => Err("unexpected character"),
    }
}

fn part1(input: &str) -> usize {
    let mut seen = HashSet::from([(0, 0)]);
    let (mut x, mut y) = (0, 0);

    for direction in input.trim().bytes() {
        let (dx, dy) = parse_instruction(direction).expect("input should only have directions");

        x += dx;
        y += dy;
        seen.insert((x, y));
    }

    seen.len()
}

fn part2(input: &str) -> usize {
    let mut seen = HashSet::from([(0, 0)]);
    let mut santa = (0, 0);
    let mut robot_santa = (0, 0);

    for pair in input.trim().as_bytes().chunks(2) {
        for (&direction, position) in pair.iter().zip([&mut santa, &mut robot_santa]) {
            let (dx, dy) = parse_instruction(direction).expect("input should only have directions");
            position.0 += dx;
            position.1 += dy;
            seen.insert(*position);
        }
    }
    seen.len()
}

fn main() -> std::io::Result<()> {
    aoc::run(part1, part2)
}
