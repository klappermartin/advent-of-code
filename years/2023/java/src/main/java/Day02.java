import java.io.IOException;

public class Day02 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day02::part1, Day02::part2);
  }

  private static long part1(String input) {
    return input.lines().map(Day02::parse).filter(Game::possible).mapToInt(Game::id).sum();
  }

  private static long part2(String input) {
    return input.lines().map(Day02::parse).mapToInt(Game::power).sum();
  }

  private record Game(int id, int red, int green, int blue) {
    boolean possible() {
      return red <= 12 && green <= 13 && blue <= 14;
    }

    int power() {
      return red * green * blue;
    }
  }

  private static Game parse(String line) {
    String[] fields = line.split(":");
    int id = Integer.parseInt(fields[0].substring(5));
    int red = 0, green = 0, blue = 0;
    for (String cube : fields[1].split("[;,]")) {
      String[] pair = cube.trim().split("\\s+");
      int count = Integer.parseInt(pair[0]);
      switch (pair[1]) {
        case "red" -> red = Math.max(red, count);
        case "green" -> green = Math.max(green, count);
        case "blue" -> blue = Math.max(blue, count);
        default -> throw new IllegalArgumentException("Unknown color: " + pair[1]);
      }
    }
    return new Game(id, red, green, blue);
  }
}
