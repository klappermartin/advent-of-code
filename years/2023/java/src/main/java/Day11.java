import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

public class Day11 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day11::part1, Day11::part2);
  }

  private static long part1(String input) {
    return distances(input, 1);
  }

  private static long part2(String input) {
    return distances(input, 999999);
  }

  private static long distances(String input, int offset) {
    List<Node> galaxies = new ArrayList<>();

    int lineNumber = 0;
    int verticalOffset = 0;
    List<Integer> emptyColumns = new ArrayList<>();

    for (String line : input.lines().toList()) {

      // if first line fill empty column positions (this assumes symmetrical input)
      if (lineNumber == 0) {
        for (int i = 0; i < line.length(); i++) {
          emptyColumns.add(i);
        }
      }

      // if the line is empty, increase the vertical offset for all future nodes
      if (line.matches("\\.+")) {
        verticalOffset += offset;
        lineNumber++;
        continue;
      }

      String[] lineContents = line.split("");

      for (int i = 0; i < lineContents.length; i++) {

        // if is galaxy, create node and remove position from empty column list
        if (lineContents[i].equals("#")) {
          Node galaxy = new Node(lineNumber + verticalOffset, i);
          galaxies.add(galaxy);

          // remove this position from empty col possibilites
          if (emptyColumns.contains(i)) {
            emptyColumns.remove(Integer.valueOf(i));
          }
        }
      }
      lineNumber++;
    }

    // empty columns need to apply their offset to every node on the right of them
    for (int emptyColIndex : emptyColumns) {
      for (Node galaxy : galaxies) {
        if (galaxy.originalY > emptyColIndex) {
          galaxy.y += offset;
        }
      }
    }

    long result = 0;

    // find shortest path for a galaxy to all other galaxies
    for (int i = 0; i < galaxies.size(); i++) {

      for (int j = i + 1; j < galaxies.size(); j++) {

        // find path to another galaxy
        int lengthBetweenGalaxies =
            Math.abs(galaxies.get(j).x - galaxies.get(i).x)
                + Math.abs(galaxies.get(j).y - galaxies.get(i).y);

        result += lengthBetweenGalaxies;
      }
    }

    return result;
  }

  private static class Node {

    // for offsetting purposes;
    public int originalY;

    public int x;
    public int y;

    public Node(int x, int y) {

      this.x = x;

      this.y = y;
      this.originalY = y;
    }
  }
}
