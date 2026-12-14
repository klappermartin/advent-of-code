import java.io.IOException;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class Day14 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day14::part1, Day14::part2);
  }

  private static long part1(String input) {
    return load(rollRocksUp(parse(input)));
  }

  private static long part2(String input) {
    List<List<String>> grid = parse(input);
    Map<List<String>, Long> seen = new HashMap<>();

    for (long i = 0; i < 1_000_000_000; i++) {
      grid = nwseCycle(grid);

      List<String> uniqueKey = new ArrayList<>();
      for (List<String> row : grid) {
        uniqueKey.add(String.join("", row));
      }

      if (seen.containsKey(uniqueKey)) {
        long cycle_length = i - seen.get(uniqueKey);
        i += ((1_000_000_000 - i) / cycle_length) * cycle_length;
      }

      seen.put(uniqueKey, i);
    }
    return load(grid);
  }

  private static List<List<String>> parse(String input) {
    List<List<String>> grid = new ArrayList<>();

    for (String line : input.lines().toList()) {

      List<String> lineGrid = new ArrayList<>(Arrays.asList(line.split("")));

      grid.add(lineGrid);
    }

    return grid;
  }

  private static long load(List<List<String>> grid) {
    long result = 0;

    for (int i = 0; i < grid.size(); i++) {
      result +=
          String.join("", grid.get(i)).chars().filter(ch -> ch == 'O').count() * (grid.size() - i);
    }

    return result;
  }

  private static List<List<String>> nwseCycle(List<List<String>> grid) {

    // roll north
    grid = rollRocksUp(grid);

    // rotate and roll three time (west, south, east)
    for (int i = 0; i < 3; i++) {
      grid = rotateRight(grid);
      grid = rollRocksUp(grid);
    }

    // rotate back to north
    grid = rotateRight(grid);

    return grid;
  }

  private static List<List<String>> rotateRight(List<List<String>> grid) {

    int rows = grid.size();
    int cols = grid.get(0).size();

    // transpose grid
    List<List<String>> transposedGrid = new ArrayList<>();
    for (int j = 0; j < cols; j++) {

      List<String> column = new ArrayList<>();

      for (int i = 0; i < rows; i++) {

        column.add(String.valueOf(grid.get(i).get(j)));
      }
      transposedGrid.add(column);
    }

    // reverse columns
    for (int i = 0; i < rows; i++) {
      for (int j = 0; j < cols / 2; j++) {

        String track = transposedGrid.get(i).get(j);
        transposedGrid.get(i).set(j, transposedGrid.get(i).get(cols - 1 - j));
        transposedGrid.get(i).set(cols - 1 - j, track);
      }
    }

    return transposedGrid;
  }

  private static List<List<String>> rollRocksUp(List<List<String>> grid) {

    // {index: rowNumbers} for each index that is empty, empty list if #; otherwise move rock and
    // remove and add
    HashMap<Integer, List<Integer>> indexEmptyRows = new HashMap<>();

    for (int j = 0; j < grid.size(); j++) {

      List<String> row = grid.get(j);

      for (int i = 0; i < row.size(); i++) {

        // if row has space for a rock, save that information
        if (row.get(i).equals(".")) {

          if (indexEmptyRows.containsKey(i)) {
            indexEmptyRows.get(i).add(j);
          } else {
            indexEmptyRows.put(i, new ArrayList<>(Arrays.asList(j)));
          }

          // if a # is hit, nothing can move to a smaller row than the next one
        } else if (row.get(i).equals("#")) {

          if (indexEmptyRows.containsKey(i)) {
            indexEmptyRows.put(i, new ArrayList<>());
          }

          // if a rollable rock is hit, move it to the smallest position, occupy this one, then mark
          // its prev as clear
        } else {

          if (indexEmptyRows.containsKey(i)) {

            // skip if the rock need to stay
            if (indexEmptyRows.get(i).isEmpty()) {
              continue;
            }

            int smallestRow = indexEmptyRows.get(i).get(0);

            // set to 0
            grid.get(smallestRow).set(i, "O");
            grid.get(j).set(i, ".");

            // remove this from possibles, and add the now empty one
            indexEmptyRows.get(i).remove(0);
            indexEmptyRows.get(i).add(j);
          }
        }
      }
    }
    return grid;
  }
}
