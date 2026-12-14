import java.io.IOException;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;

public class Day12 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day12::part1, Day12::part2);
  }

  private static long part1(String input) {
    long result = 0;
    for (Row row : parse(input)) {
      result += countCombinations(row.springs, row.groups, 0);
    }
    return result;
  }

  private static long part2(String input) {
    long result = 0;
    for (Row row : parse(input)) {
      String springs = row.springs;
      List<String> brokenGroups = row.groups;
      springs = springs + "?" + springs + "?" + springs + "?" + springs + "?" + springs;
      int count = 0;
      int limit = brokenGroups.size();
      while (count < 4) {
        for (int i = 0; i < limit; i++) {
          brokenGroups.add(brokenGroups.get(i));
        }
        count++;
      }
      result += new Counter().part2(springs, brokenGroups, 0, 0, 0);
    }
    return result;
  }

  private record Row(String springs, List<String> groups) {}

  private static List<Row> parse(String input) {
    List<Row> rows = new ArrayList<>();
    for (String line : input.lines().toList()) {
      String[] fields = line.split(" ");
      rows.add(new Row(fields[0], new ArrayList<>(Arrays.asList(fields[1].split(",")))));
    }
    return rows;
  }

  private static boolean canBuildGroups(String springs, List<String> groupInfo) {

    List<Integer> groupSizes = new ArrayList<>();

    int currentGroupSize = 0;
    for (int i = 0; i < springs.length(); i++) {

      // determine where the group ends
      if (String.valueOf(springs.charAt(i)).equals(".")) {

        if (currentGroupSize > 0) {
          groupSizes.add(currentGroupSize);
        }
        currentGroupSize = 0;

      } else if (String.valueOf(springs.charAt(i)).equals("#")) {

        currentGroupSize += 1;
      }

      // if there is a group leftover that wasn't closed, close it
      if (currentGroupSize > 0 && i == springs.length() - 1) {
        groupSizes.add(currentGroupSize);
      }
    }

    // return if there are fewer groups found than are needed
    if (groupInfo.size() != groupSizes.size()) {
      return false;
    }

    // compare if the groups are the same
    for (int i = 0; i < groupInfo.size(); i++) {

      if (!(groupSizes.get(i) == Integer.parseInt(groupInfo.get(i)))) {
        return false;
      }
    }

    return true;
  }

  private static int countCombinations(
      String currentSprings, List<String> groupInfo, int currentPosition) {

    // else start recursion
    int count = 0;

    // exit condition: a combination as long as the input string
    if (currentPosition == currentSprings.length()) {

      // result + 1 if it fits
      if (canBuildGroups(currentSprings, groupInfo)) {
        count += 1;
        return count;
      } else {
        return count;
      }
    }

    // if its a ?, it can be either . or #;
    if (String.valueOf(currentSprings.charAt(currentPosition)).equals("?")) {

      String brokenString =
          currentSprings.substring(0, currentPosition)
              + "#"
              + currentSprings.substring(currentPosition + 1, currentSprings.length());

      String workingString =
          currentSprings.substring(0, currentPosition)
              + "."
              + currentSprings.substring(currentPosition + 1, currentSprings.length());

      int brokenCount = countCombinations(brokenString, groupInfo, currentPosition + 1);
      int workingCount = countCombinations(workingString, groupInfo, currentPosition + 1);

      return brokenCount + workingCount;
    } else {
      return countCombinations(currentSprings, groupInfo, currentPosition + 1);
    }
  }

  private static class Counter {

    private HashMap<List<Integer>, Long> possibilityCounts;

    public Counter() {
      this.possibilityCounts = new HashMap<>();
    }

    public long part2(
        String currentSprings,
        List<String> groupInfo,
        int currentSpringPosition,
        int currentGroupIndex,
        int currentGroupSize) {

      // Unique Key from the 3 values listed below (Objects.hash did not work)
      List<Integer> uniqueKey =
          new ArrayList<>(
              Arrays.asList(currentSpringPosition, currentGroupIndex, currentGroupSize));

      // if we know what the combo of
      // the position we are at
      // the group we are trying to fill
      // its current size
      // we can re-use our result

      if (this.possibilityCounts.containsKey(uniqueKey)) {
        return this.possibilityCounts.get(uniqueKey);
      }

      // string is filled completely
      if (currentSpringPosition == currentSprings.length()) {

        // if all groups are fulfilled and nothing is left, this is a valid combination
        if (currentGroupIndex == groupInfo.size() && currentGroupSize == 0) {
          long result = 1;
          return result;
        }

        // if all groups except the last are filled and the leftover has the right size, this is a
        // valid combination
        if ((currentGroupIndex == groupInfo.size() - 1)
            && currentGroupSize == Integer.parseInt(groupInfo.get(currentGroupIndex))) {
          long result = 1;
          return result;
        }

        // if none of that, its not valid
        long result = 0;
        return result;
      }

      long result = 0;
      // if the string is not filled, check if there is need to look at the next group, make group
      // bigger and try again
      String currentValue = String.valueOf(currentSprings.charAt(currentSpringPosition));

      List<String> questionMarkPos = new ArrayList<>(Arrays.asList(".", "#"));

      // for both possibilities of either . or #; Treat the case when they occur normally or fill
      // them
      // if there is a ?
      for (String possibility : questionMarkPos) {

        // consider both . and # at this position (either natural or via ?)
        if (currentValue.equals(possibility) || currentValue.equals("?")) {

          // if there was no # before this dot, just go to next character
          if (possibility.equals(".") && currentGroupSize == 0) {
            result +=
                part2(currentSprings, groupInfo, currentSpringPosition + 1, currentGroupIndex, 0);

            // if there is an active group before this dot, there are groups left to close and the
            // current group is as big as it should be, go to next character and next group
          } else if (possibility.equals(".")
              && currentGroupSize > 0
              && currentGroupIndex < groupInfo.size()
              && Integer.parseInt(groupInfo.get(currentGroupIndex)) == currentGroupSize) {
            result +=
                part2(
                    currentSprings, groupInfo, currentSpringPosition + 1, currentGroupIndex + 1, 0);

            // if a hashtag is hit, go to next character and increase the group size
          } else if (possibility.equals("#")) {
            result +=
                part2(
                    currentSprings,
                    groupInfo,
                    currentSpringPosition + 1,
                    currentGroupIndex,
                    currentGroupSize + 1);
          }
        }
      }

      // remember the combination and return the accumulated result
      this.possibilityCounts.put(uniqueKey, result);
      return result;
    }
  }
}
