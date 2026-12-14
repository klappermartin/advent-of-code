import java.io.IOException;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

public class Day04 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day04::part1, Day04::part2);
  }

  private static long part1(String input) {
    return parse(input).stream().mapToInt(ScratchCard::score).sum();
  }

  private static long part2(String input) {
    return countCards(parse(input));
  }

  private record ScratchCard(int matches, int score) {}

  private static List<ScratchCard> parse(String input) {
    List<ScratchCard> cards = new ArrayList<>();
    for (String line : input.lines().toList()) {
      String[] fields = line.split(":")[1].trim().split("\\s*\\|\\s*");
      Set<Integer> winning = new HashSet<>();
      for (String num : fields[0].split("\\s+")) winning.add(Integer.parseInt(num));
      int matches = 0;
      int score = 0;
      for (String num : fields[1].split("\\s+")) {
        if (winning.contains(Integer.parseInt(num))) {
          matches++;
          score = score == 0 ? 1 : score * 2;
        }
      }
      cards.add(new ScratchCard(matches, score));
    }
    return cards;
  }

  private static int countCards(List<ScratchCard> cards) {
    int[] counts = new int[cards.size()];
    Arrays.fill(counts, 1);
    for (int i = 0; i < cards.size(); i++) {
      for (int offset = 1; offset <= cards.get(i).matches && i + offset < cards.size(); offset++) {
        counts[i + offset] += counts[i];
      }
    }
    return Arrays.stream(counts).sum();
  }
}
