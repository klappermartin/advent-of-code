package com.klapperking.aoc;

import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;

public class Runner {
  public static void main(String[] args) throws IOException {
    if (args.length < 1 || args.length > 2 || (args.length == 2 && !args[1].matches("[12]"))) {
      throw new IllegalArgumentException("Expected DAY [1|2]");
    }
    byte[] data = System.in.readAllBytes();
    if (args.length == 1 || args[1].equals("1")) solve(args[0], new ByteArrayInputStream(data), true);
    if (args.length == 1 || args[1].equals("2")) solve(args[0], new ByteArrayInputStream(data), false);
  }

  private static void solve(String day, InputStream input, boolean part1) throws IOException {
    switch (day) {
      case "01" -> com.klapperking.aoc.day01.Main.solve(input, part1);
      case "02" -> com.klapperking.aoc.day02.Main.solve(input, part1);
      case "03" -> com.klapperking.aoc.day03.Main.solve(input, part1);
      case "04" -> com.klapperking.aoc.day04.Main.solve(input, part1);
      case "05" -> com.klapperking.aoc.day05.Day05Solution.solve(input, part1);
      case "06" -> com.klapperking.aoc.day06.Day06Solution.solve(input, part1);
      case "07" -> com.klapperking.aoc.day07.Day07Solution.solve(input, part1);
      case "08" -> com.klapperking.aoc.day08.Day08Solution.solve(input, part1);
      case "09" -> com.klapperking.aoc.day09.Day09Solution.solve(input, part1);
      case "10" -> com.klapperking.aoc.day10.Day10Solution.solve(input, part1);
      case "11" -> com.klapperking.aoc.day11.Day11Solution.solve(input, part1);
      case "12" -> com.klapperking.aoc.day12.Day12Solution.solve(input, part1);
      case "13" -> com.klapperking.aoc.day13.Day13Solution.solve(input, part1);
      case "14" -> com.klapperking.aoc.day14.Day14Solution.solve(input, part1);
      case "15" -> com.klapperking.aoc.day15.Day15Solution.solve(input, part1);
      case "16" -> com.klapperking.aoc.day16.Day16Solution.solve(input, part1);
      case "17" -> com.klapperking.aoc.day17.Day17Solution.solve(input, part1);
      default -> throw new IllegalArgumentException("Unknown day: " + day);
    }
  }
}
