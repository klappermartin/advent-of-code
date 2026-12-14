package com.klapperking.aoc.day02;


import com.klapperking.aoc.day02.solution.part01.Part01Solution;
import com.klapperking.aoc.day02.solution.part02.Part02Solution;

public class Main {
  public static void main(String[] args) throws java.io.IOException {
    com.klapperking.aoc.Runner.run(args, Main::solve);
  }

  public static void solve(java.io.InputStream stream, boolean part1) throws java.io.IOException {
    String input = new String(stream.readAllBytes(), java.nio.charset.StandardCharsets.UTF_8);
    System.out.println(Day02Solution(part1, input));
  }

  private static int Day02Solution(boolean part1, String input) {

    String[] lines = input.split("\\n");
    int result = 0;

    for (String line : lines) {

      if (part1 == true) {

        int gameId = Part01Solution.getGameId(line);

        result += gameId;
      } else {
        int power = Part02Solution.powerOfMinimumCubesToGame(line);

        result += power;
      }
    }

    return result;
  }
}
