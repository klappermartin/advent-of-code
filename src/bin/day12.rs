use std::cmp::Reverse;
use std::collections::{BinaryHeap, HashMap};

#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash)]
struct Point {
    x: usize,
    y: usize,
}

impl Point {
    const fn is_boundary(self, size: usize) -> bool {
        self.x == 0 || self.y == 0 || self.x == size - 1 || self.y == size - 1
    }

    const fn scale(self, factor: usize) -> Self {
        Self {
            x: self.x * factor,
            y: self.y * factor,
        }
    }

    const fn translate(self, origin: Self) -> Self {
        Self {
            x: self.x + origin.x,
            y: self.y + origin.y,
        }
    }
}

type Edge = (Point, usize);
type Graph = HashMap<Point, Vec<Edge>>;

struct Diagram {
    size: usize,
    cells: Vec<(Point, char)>,
}

impl Diagram {
    fn parse(rows: &[&str]) -> Self {
        let mut cells = Vec::new();
        for (y, row) in rows.iter().enumerate() {
            assert_eq!(row.chars().count(), rows.len(), "expected a square diagram");
            for (x, name) in row.chars().enumerate() {
                if name != '#' {
                    cells.push((Point { x, y }, name));
                }
            }
        }
        Self {
            size: rows.len(),
            cells,
        }
    }
}

struct RoomSpec {
    recursive: Diagram,
    mundane: Diagram,
}

struct Schematic {
    mundane_size: usize,
    recursive_size: usize,
    rooms: HashMap<char, RoomSpec>,
}

impl Schematic {
    fn parse(input: &str) -> Self {
        let rows: Vec<_> = input.lines().collect();
        let mut sections = rows.split(|row| row.is_empty()).filter(|s| !s.is_empty());
        let mut rooms = HashMap::new();
        while let Some(header) = sections.next() {
            let header = header.first().expect("room header");
            let name = header
                .strip_prefix("Room \"")
                .expect("room prefix")
                .strip_suffix("\":")
                .expect("room suffix")
                .parse::<char>()
                .expect("single-character room name");
            let recursive = Diagram::parse(sections.next().expect("recursive diagram"));
            let mundane = Diagram::parse(sections.next().expect("mundane diagram"));
            rooms.insert(name, RoomSpec { recursive, mundane });
        }

        let first = rooms.values().next().expect("nonempty schematic");
        let mundane_size = first.mundane.size;
        let recursive_size = first.recursive.size;
        for spec in rooms.values() {
            assert_eq!(
                spec.mundane.size, mundane_size,
                "unequal mundane room sizes"
            );
            assert_eq!(
                spec.recursive.size, recursive_size,
                "unequal recursive room sizes"
            );
        }
        Self {
            mundane_size,
            recursive_size,
            rooms,
        }
    }

    fn shortest_path(&self, start_room: char, expansions: usize) -> usize {
        let initial = self.rooms.get(&start_room).expect("initial deployment");
        let mut rooms = RoomCatalog::mundane(self);
        // All children come from the previous depth, even when a room contains itself.
        for _ in 0..expansions {
            rooms = rooms.expand_once(self);
        }
        // The initial deployment doesn't count as an expansion.
        Room::compose(&initial.recursive, &rooms)
            .shortest_crossing()
            .expect("reachable receiving department")
    }
}

struct RoomCatalog {
    size: usize,
    rooms: HashMap<char, Graph>,
}

impl RoomCatalog {
    fn mundane(schematic: &Schematic) -> Self {
        let size = schematic.mundane_size;
        let mut rooms = HashMap::new();
        for (&name, spec) in &schematic.rooms {
            let room = Room::from_tiles(&spec.mundane);
            rooms.insert(name, room.compress());
        }
        Self { size, rooms }
    }

    fn expand_once(&self, schematic: &Schematic) -> Self {
        let size = schematic.recursive_size * self.size;
        let mut rooms = HashMap::new();
        for (&name, spec) in &schematic.rooms {
            let room = Room::compose(&spec.recursive, self);
            rooms.insert(name, room.compress());
        }
        Self { size, rooms }
    }
}

struct Room {
    size: usize,
    graph: Graph,
}

impl Room {
    fn from_tiles(grid: &Diagram) -> Self {
        let mut graph = Graph::new();
        for &(point, tile) in &grid.cells {
            assert_eq!(tile, '.', "expected a floor tile");
            graph.insert(point, Vec::new());
        }
        connect_neighbors(&mut graph, 1);
        Self {
            size: grid.size,
            graph,
        }
    }

    fn compose(grid: &Diagram, children: &RoomCatalog) -> Self {
        let mut graph = Graph::new();
        for &(cell, name) in &grid.cells {
            let child = children.rooms.get(&name).expect("defined child room");
            // Each occurrence gets its own coordinates but reuses the same distances.
            let origin = cell.scale(children.size);
            for (&door, paths) in child {
                let point = door.translate(origin);
                let edges = paths
                    .iter()
                    .map(|&(to, cost)| (to.translate(origin), cost))
                    .collect();
                graph.insert(point, edges);
            }
        }
        connect_neighbors(&mut graph, children.size);
        Self {
            size: grid.size * children.size,
            graph,
        }
    }

    /// Shortest distance to each reachable point from the nearest start.
    fn dijkstra(&self, starts: &[Point]) -> HashMap<Point, usize> {
        let mut distances = HashMap::new();
        let mut queue = BinaryHeap::new();
        for &start in starts {
            queue.push(Reverse((0, start)));
        }

        while let Some(Reverse((distance, point))) = queue.pop() {
            if distances.contains_key(&point) {
                continue;
            }
            distances.insert(point, distance);
            for &(next, cost) in self.graph.get(&point).expect("known doorway") {
                if !distances.contains_key(&next) {
                    queue.push(Reverse((distance + cost, next)));
                }
            }
        }
        distances
    }

    /// Every traversal enters and leaves through boundary cells. Keeping the
    /// shortest distance between each reachable pair preserves these traversals
    /// in larger rooms. A doorway that leads only back to itself is a dead end.
    fn compress(&self) -> Graph {
        let doors: Vec<_> = self
            .graph
            .keys()
            .copied()
            .filter(|p| p.is_boundary(self.size))
            .collect();
        let mut paths = Graph::new();
        for &start in &doors {
            let distances = self.dijkstra(&[start]);
            let mut edges = Vec::new();
            for &end in &doors {
                if start == end {
                    continue;
                }
                if let Some(&distance) = distances.get(&end) {
                    edges.push((end, distance));
                }
            }
            if !edges.is_empty() {
                paths.insert(start, edges);
            }
        }
        paths
    }

    fn shortest_crossing(&self) -> Option<usize> {
        let entrances: Vec<_> = self.graph.keys().copied().filter(|p| p.x == 0).collect();
        self.dijkstra(&entrances)
            .into_iter()
            .filter(|(p, _)| p.x == self.size - 1)
            .map(|(_, distance)| distance)
            .min()
    }
}

/// Only cross cell boundaries: paths within each cell are already in the graph.
fn connect_neighbors(graph: &mut Graph, cell_size: usize) {
    let points: Vec<_> = graph.keys().copied().collect();
    for point in points {
        let Point { x, y } = point;
        // Right and down cover each pair once, since connections go both ways.
        if (x + 1).is_multiple_of(cell_size) {
            connect_if_present(graph, point, Point { x: x + 1, y });
        }
        if (y + 1).is_multiple_of(cell_size) {
            connect_if_present(graph, point, Point { x, y: y + 1 });
        }
    }
}

fn connect_if_present(graph: &mut Graph, point: Point, neighbor: Point) {
    if let Some(edges) = graph.get_mut(&neighbor) {
        edges.push((point, 1));
        graph
            .get_mut(&point)
            .expect("known point")
            .push((neighbor, 1));
    }
}

fn part1(input: &str) -> usize {
    Schematic::parse(input).shortest_path('T', 8)
}

fn part2(_input: &str) -> usize {
    todo!()
}

fn main() -> std::io::Result<()> {
    aoc2026::run(part1, part2)
}
