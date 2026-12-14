import java.io.IOException;
import java.math.BigInteger;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class Day08 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day08::part1, Day08::part2);
  }

  private static long part1(String input) {
    Network network = parse(input);
    return steps(network, "AAA", "ZZZ");
  }

  private static BigInteger part2(String input) {
    Network network = parse(input);
    BigInteger result = BigInteger.ONE;
    for (String start : network.nodes.keySet()) {
      if (start.endsWith("A")) {
        BigInteger count = BigInteger.valueOf(steps(network, start, "Z"));
        result = result.multiply(count).divide(result.gcd(count));
      }
    }
    return result;
  }

  private record Node(String left, String right) {}

  private record Network(String moves, Map<String, Node> nodes) {}

  private static Network parse(String input) {
    List<String> lines = input.lines().filter(line -> !line.isBlank()).toList();
    Map<String, Node> nodes = new HashMap<>();
    for (String line : lines.subList(1, lines.size())) {
      String[] fields = line.split("=");
      String[] edges = fields[1].replace("(", "").replace(")", "").split(",");
      nodes.put(fields[0].trim(), new Node(edges[0].trim(), edges[1].trim()));
    }
    return new Network(lines.getFirst(), nodes);
  }

  private static long steps(Network network, String current, String suffix) {
    long count = 0;
    while (!current.endsWith(suffix)) {
      Node node = network.nodes.get(current);
      if (node == null) throw new IllegalArgumentException("Unknown node: " + current);
      char move = network.moves.charAt((int) (count % network.moves.length()));
      current = move == 'L' ? node.left : node.right;
      count++;
    }
    return count;
  }
}
