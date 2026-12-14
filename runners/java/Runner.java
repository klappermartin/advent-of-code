import java.io.IOException;
import java.nio.charset.StandardCharsets;

/** Reads stdin once and prints the requested puzzle answers. */
final class Runner {
  @FunctionalInterface
  interface Solver {
    Number solve(String input);
  }

  static void run(String[] args, Solver part1, Solver part2) throws IOException {
    if (args.length > 1 || (args.length == 1 && !args[0].matches("[12]"))) {
      throw new IllegalArgumentException("Expected [1|2]");
    }
    String input = new String(System.in.readAllBytes(), StandardCharsets.UTF_8);
    if (args.length == 0 || args[0].equals("1")) System.out.println(part1.solve(input));
    if (args.length == 0 || args[0].equals("2")) System.out.println(part2.solve(input));
  }
}
