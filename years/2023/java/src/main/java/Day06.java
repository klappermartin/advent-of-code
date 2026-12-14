import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

public class Day06 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day06::part1, Day06::part2);
  }

  private static long part1(String input) {
    return parse(input).stream().mapToInt(Race::ways).reduce(1, (a, b) -> a * b);
  }

  private static long part2(String input) {
    return parse(input.replace(" ", "")).getFirst().ways();
  }

  private record Race(long time, long distance) {
    int ways() {
      int count = 0;
      for (long t = 0; t < time; t++) {
        if (t * (time - t) > distance) count++;
      }
      return count;
    }
  }

  private static List<Race> parse(String input) {
    List<String> lines = input.lines().toList();
    String[] times = lines.getFirst().split(":")[1].trim().split("\\s+");
    String[] distances = lines.getLast().split(":")[1].trim().split("\\s+");
    List<Race> races = new ArrayList<>();
    for (int i = 0; i < times.length; i++) {
      races.add(new Race(Long.parseLong(times[i]), Long.parseLong(distances[i])));
    }
    return races;
  }
}
