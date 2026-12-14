package com.klapperking.aoc.day03;


import com.klapperking.aoc.day03.solution.part01.Part01Solution;

public class Main {
  public static void main(String[] args) throws java.io.IOException {
    com.klapperking.aoc.Runner.run(args, Main::solve);
  }

  public static void solve(java.io.InputStream stream, boolean part1) throws java.io.IOException {
    String input = new String(stream.readAllBytes(), java.nio.charset.StandardCharsets.UTF_8);
    System.out.println(Part01Solution.solution(input, part1));
  }
}
