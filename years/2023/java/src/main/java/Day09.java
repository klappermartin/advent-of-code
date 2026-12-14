import java.io.IOException;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

public class Day09 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day09::part1, Day09::part2);
  }

  private static long part1(String input) {
    return extrapolate(input, false);
  }

  private static long part2(String input) {
    return extrapolate(input, true);
  }

  private static long extrapolate(String input, boolean backwards) {
    List<List<Long>> allReadings = new ArrayList<>();

    for (String line : input.lines().toList()) {

      String[] strings = line.split(" ");
      List<Long> nums = new ArrayList<>();

      for (int i = 0; i < strings.length; i++) {
        nums.add(Long.parseLong(strings[i]));
      }

      allReadings.add(nums);
    }
    long finalResult = 0;

    for (List<Long> lineReadings : allReadings) {

      if (backwards) {
        Collections.reverse(lineReadings);
      }
      List<Long> lastElements = new ArrayList<>();
      boolean allZeros = false;

      while (!allZeros) {

        // keep last element for later
        lastElements.add(lineReadings.get(lineReadings.size() - 1));

        for (int i = 0; i < lineReadings.size() - 1; i += 1) {

          Long first = lineReadings.get(i);
          Long second = lineReadings.get(i + 1);
          Long result = second - first;

          lineReadings.set(i, result);
        }

        lineReadings.remove(lineReadings.size() - 1);
        allZeros = lineReadings.stream().allMatch(value -> value.equals(0L));
      }

      // sum up last elements in order to get next element in original
      long nextValue = 0;

      for (int i = 0; i < lastElements.size(); i++) {
        nextValue += lastElements.get(i);
      }
      finalResult += nextValue;
    }

    return finalResult;
  }
}
