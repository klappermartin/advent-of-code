package com.klapperking.aoc.day07;

import java.util.*;
import java.io.*;

public class Main {
  public static void main(String[] args) throws java.io.IOException {
    com.klapperking.aoc.Runner.run(args, Main::solve);
  }

  public static void solve(InputStream inputStream, boolean part1) {
    Day07Parser fileParser = new Day07Parser(inputStream, part1);
    List<Hand> hands = fileParser.getHands();

    // rank hands based on first card value
    // 1 sort by type
    hands.sort(new Hand.HandComparator());

    long totalWinnings = 0;
    for (int i = 0; i < hands.size(); i++) {
      int rank = i + 1;
      totalWinnings += rank * hands.get(i).getBid();
    }

    System.out.println(totalWinnings);
  }
}
