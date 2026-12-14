package com.klapperking.aoc;

import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;

public class Runner {
  @FunctionalInterface
  public interface Solver {
    void solve(InputStream input, boolean part1) throws IOException;
  }

  public static void run(String[] args, Solver solver) throws IOException {
    if (args.length > 1 || (args.length == 1 && !args[0].matches("[12]"))) {
      throw new IllegalArgumentException("Expected [1|2]");
    }
    byte[] data = System.in.readAllBytes();
    if (args.length == 0 || args[0].equals("1")) solver.solve(new ByteArrayInputStream(data), true);
    if (args.length == 0 || args[0].equals("2"))
      solver.solve(new ByteArrayInputStream(data), false);
  }
}
