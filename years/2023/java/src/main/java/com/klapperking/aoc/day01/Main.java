package com.klapperking.aoc.day01;


import com.klapperking.aoc.day01.solution.part01.Part01Solution;
import com.klapperking.aoc.day01.solution.part02.Part02Solution;

public class Main {
  public static void main(String[] args) throws java.io.IOException {
    com.klapperking.aoc.Runner.run(args, Main::solve);
  }

  public static void solve(java.io.InputStream stream, boolean part1) throws java.io.IOException {
    String input = new String(stream.readAllBytes(), java.nio.charset.StandardCharsets.UTF_8);
    System.out.println(Day01Solution(part1, input));
  }

  private static Integer Day01Solution(boolean part1, String input) {

    String lines[] = input.split("\\n");
    Integer result = 0;
    String calibrationNumber;

    for (String line : lines) {

      if (part1 == true) {
        calibrationNumber = Part01Solution.extractOriginal(line);
      } else {
        calibrationNumber = Part02Solution.extractOriginal(line);
      }

      result += Integer.parseInt(calibrationNumber);
    }

    return result;
  }
}
