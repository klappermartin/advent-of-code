import java.io.IOException;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;

public class Day07 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day07::part1, Day07::part2);
  }

  private static long part1(String input) {
    return winnings(input, false);
  }

  private static long part2(String input) {
    return winnings(input, true);
  }

  private static long winnings(String input, boolean jokers) {
    List<Hand> hands = new ArrayList<>();

    for (String line : input.lines().toList()) {

      // each line holds a a hand and a bid
      String[] handInfo = line.split(" ");

      int bid = Integer.parseInt(handInfo[1]);
      Hand hand = new Hand(handInfo[0].split(""), bid, jokers);

      hands.add(hand);
    }
    // rank hands based on first card value
    // 1 sort by type
    hands.sort(
        Comparator.comparingInt(Hand::getType)
            .thenComparing(hand -> hand.cards, Hand::compareCardLists));

    long totalWinnings = 0;
    for (int i = 0; i < hands.size(); i++) {
      int rank = i + 1;
      totalWinnings += (long) rank * hands.get(i).getBid();
    }

    return totalWinnings;
  }

  private static final class Hand {

    private int type = 0;
    private int bid;
    private int jValue = 11;

    private List<Integer> cards;

    Hand(String[] cardStrings, Integer bid, boolean jokers) {

      this.bid = bid;
      this.cards = new ArrayList<>();

      if (jokers) {
        jValue = 1;
      }

      for (String card : cardStrings) {

        if (Character.isDigit(card.charAt(0))) {
          cards.add(Integer.parseInt(card));
          continue;
        }

        cards.add(
            switch (card) {
              case "T" -> 10;
              case "J" -> jValue;
              case "Q" -> 12;
              case "K" -> 13;
              case "A" -> 14;
              default -> throw new IllegalArgumentException("Unknown card: " + card);
            });
      }
      calcType(this.cards);
    }

    Integer getType() {
      return this.type;
    }

    Integer getBid() {
      return this.bid;
    }

    private void calcType(List<Integer> cards) {

      if (this.jValue == 1 && cards.contains(this.jValue)) {

        int jIndex = cards.indexOf(this.jValue);
        for (int jVal = 2; jVal < 15; jVal++) {

          if (jVal == this.jValue) continue;

          cards.set(jIndex, jVal);

          calcType(cards);
        }
        cards.set(jIndex, this.jValue);
      }

      HashMap<Integer, Integer> counts = new HashMap<>();

      for (int card : cards) {

        if (counts.get(card) == null) {
          counts.put(card, 1);
          continue;
        }

        counts.put(card, counts.get(card) + 1);
      }

      int type =
          switch (counts.size()) {
            case 5 -> 0;
            case 4 -> 1;
            case 3 -> counts.containsValue(3) ? 3 : 2;
            case 2 -> counts.containsValue(3) ? 4 : 5;
            case 1 -> 6;
            default -> throw new IllegalArgumentException("Invalid hand");
          };

      this.type = Math.max(type, this.type);
    }

    private static int compareCardLists(List<Integer> cards1, List<Integer> cards2) {

      for (int i = 0; i < cards1.size(); i++) {

        int cardComparison = Integer.compare(cards1.get(i), cards2.get(i));

        if (cardComparison != 0) {
          return cardComparison;
        }
      }

      return 0;
    }
  }
}
