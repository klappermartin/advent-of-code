package com.klapperking.aoc.day04;


import com.klapperking.aoc.day04.solution.part01.Solution;

public class Main {
  public static void main(String[] args) throws java.io.IOException {
    com.klapperking.aoc.Runner.run(args, Main::solve);
  }

  public static void solve(java.io.InputStream stream, boolean part1) throws java.io.IOException {
    String input = new String(stream.readAllBytes(), java.nio.charset.StandardCharsets.UTF_8);
    System.out.println(Solution.solution(input, part1));
  }
}
