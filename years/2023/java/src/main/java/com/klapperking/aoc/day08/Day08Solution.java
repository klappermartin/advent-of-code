package com.klapperking.aoc.day08;

import java.io.*;
import java.math.BigInteger;

public class Day08Solution {

  public static void solve(InputStream inputStream, boolean part1) {
    Day08Parser parser = new Day08Parser(inputStream);
    parser.parseFile();

    // given a graph, follow the edges based on LR instructions
    Graph graph = parser.getGraph();
    String[] moves = parser.getMoveInstructions();

    if (part1) {
      int stepCounter = Part01Solution.solution(graph, moves);
      System.out.println(stepCounter);
    } else {
      BigInteger stepCounter = Part02Solution.solution(graph, moves);
      System.out.println(stepCounter);
    }

  }
}
