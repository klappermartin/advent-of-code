fn parse_input(input: &str) -> impl Iterator<Item = [usize; 3]> + '_ {
    input.lines().map(|line| {
        let mut dimensions = line
            .split('x')
            .map(|s| s.parse::<usize>().expect("invalid parcel dimension"));

        [
            dimensions.next().expect("missing width"),
            dimensions.next().expect("missing height"),
            dimensions.next().expect("missing length"),
        ]
    })
}

fn part1(input: &str) -> usize {
    parse_input(input)
        .map(|mut dimensions| {
            dimensions.sort_unstable();
            let [a, b, c] = dimensions;
            let surface = 2 * (a * b + b * c + a * c);
            let slack = a * b;

            surface + slack
        })
        .sum()
}

fn part2(input: &str) -> usize {
    parse_input(input)
        .map(|mut dimensions| {
            dimensions.sort_unstable();
            let [a, b, c] = dimensions;
            let ribbon = 2 * a + 2 * b;
            let bow = a * b * c;

            ribbon + bow
        })
        .sum()
}

fn main() -> std::io::Result<()> {
    aoc::run(part1, part2)
}
