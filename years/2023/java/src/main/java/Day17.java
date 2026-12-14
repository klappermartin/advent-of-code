import java.io.IOException;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

public class Day17 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day17::part1, Day17::part2);
  }

  private static long part1(String input) {

    List<Integer[]> mutGrid = new ArrayList<>();

    for (String line : input.lines().toList()) {

      List<Integer> lineContent = new ArrayList<>();

      for (String c : line.split("")) {
        lineContent.add(Integer.parseInt(c));
      }

      mutGrid.add(lineContent.toArray(new Integer[0]));
    }

    Integer[][] grid = mutGrid.toArray(new Integer[0][0]);
    Graph graph = buildGraph(grid);
    long result = 0;
    // Bad implementation of starting and ending on the right node
    Node start = new Node(0, 0);

    Graph resultGraph = dijkstra(graph, start);

    Node end = new Node(grid.length - 1, grid[0].length - 1);
    for (Node node : resultGraph.adjacencyList.keySet()) {

      if (node.equals(end)) {

        for (Node pathNode : node.shortestPath) {

          if (!pathNode.equals(start)) {
            result += pathNode.distance;
          }
        }
      }
    }
    return result;
  }

  private static long part2(String ignored) {
    throw new UnsupportedOperationException("Day 17 part 2 is not implemented");
  }

  private static Graph buildGraph(Integer[][] grid) {

    Graph graph = new Graph();

    // go through gird and create nodes and edges (edge to vert & horizontal adjacent nodes)

    for (int i = 0; i < grid.length; i++) {

      for (int j = 0; j < grid[0].length; j++) {

        Node node = new Node(i, j);

        // if the node is known, dont add it again
        if (!graph.adjacencyList.containsKey(node)) {
          graph.addNode(node);
        }

        // add edges to this node
        for (int k = -1; k <= 1; k++) {

          for (int l = -1; l <= 1; l++) {

            // skip diagonally adjacent
            if (Math.abs(k) - Math.abs(l) == 0) {
              continue;
            }

            // skip out of bounds
            if (i + k < 0 || i + k >= grid.length || j + l < 0 || j + l >= grid.length) {
              continue;
            }

            // again: if the node is known, dont add it again

            Node adjNode = new Node(i + k, j + l);
            if (!graph.adjacencyList.containsKey(adjNode)) {
              graph.addNode(adjNode);
            }

            // add edge
            graph.addEdge(node, adjNode, grid[i + k][j + l]);
          }
        }
      }
    }

    return graph;
  }

  private static Node getLowestDistanceNode(Set<Node> unsettledNodes) {

    Node lowestDistanceNode = null;
    int lowestDistance = Integer.MAX_VALUE;

    for (Node node : unsettledNodes) {

      if (lowestDistanceNode == null) {
        lowestDistanceNode = node;
      }

      int nodeDistance = node.distance;
      if (nodeDistance < lowestDistance) {
        lowestDistance = nodeDistance;
        lowestDistanceNode = node;
      }
    }

    if (lowestDistanceNode == null) throw new IllegalArgumentException("No unsettled nodes");
    return lowestDistanceNode;
  }

  private static void calculateMinDistance(Node node, int edgeWeight, Node source) {

    if (source.distance + edgeWeight < node.distance) {

      if (node.distance == Integer.MAX_VALUE) {
        node.distance = edgeWeight;
      } else {
        node.distance += edgeWeight;
      }

      List<Node> shortestPath = new ArrayList<>(source.shortestPath);
      shortestPath.add(source);
      node.shortestPath = shortestPath;
    }
  }

  private static Graph dijkstra(Graph graph, Node startNode) {

    Set<Node> settled = new HashSet<>();
    Set<Node> unsettled = new HashSet<>();
    unsettled.add(startNode);

    while (unsettled.size() > 0) {

      Node current = getLowestDistanceNode(unsettled);
      unsettled.remove(current);

      Map<Node, Integer> edges = graph.adjacencyList.get(current);
      if (edges == null) throw new IllegalStateException("Missing graph node");
      for (Map.Entry<Node, Integer> pair : edges.entrySet()) {

        Node adjacentNode = pair.getKey();
        int edgeWeight = pair.getValue();

        if (!settled.contains(adjacentNode)) {
          calculateMinDistance(adjacentNode, edgeWeight, current);
          unsettled.add(adjacentNode);
        }
      }
      settled.add(current);
    }

    return graph;
  }

  private static class Graph {

    Map<Node, Map<Node, Integer>> adjacencyList;

    Graph() {
      this.adjacencyList = new HashMap<>();
    }

    void addNode(Node node) {
      this.adjacencyList.put(node, new HashMap<>());
    }

    void addEdge(Node parent, Node child, int distance) {

      if (!this.adjacencyList.containsKey(parent) || !this.adjacencyList.containsKey(child)) {
        throw new IllegalArgumentException("Both nodes need to be present in Graph");
      }

      this.adjacencyList.get(parent).put(child, distance);
    }
  }

  private static class Node {

    private int x;
    private int y;

    int distance = Integer.MAX_VALUE;

    private List<Node> shortestPath = new ArrayList<>();

    Node(int x, int y) {
      this.x = x;
      this.y = y;
    }

    @Override
    public boolean equals(Object o) {

      if (o == this) {
        return true;
      }

      if (!(o instanceof Node other)) {
        return false;
      }

      if (this.x == other.x && this.y == other.y) {
        return true;
      }

      return false;
    }

    @Override
    public final int hashCode() {

      return 31 * (x + 7 * y);
    }
  }
}
