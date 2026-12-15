const fn step(c: char) -> Option<isize> {
    match c {
        '(' => Some(1),
        ')' => Some(-1),
        _ => None,
    }
}

fn part1(input: &str) -> isize {
    input.chars().filter_map(step).sum()
}

fn part2(input: &str) -> usize {
    let mut floor = 0;

    input
        .chars()
        .filter_map(step)
        .position(|delta| {
            floor += delta;
            floor < 0
        })
        .expect("Santa enters the basement")
        + 1
}

fn main() -> std::io::Result<()> {
    aoc::run(part1, part2)
}
