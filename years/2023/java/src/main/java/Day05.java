import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

public class Day05 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day05::part1, Day05::part2);
  }

  private static long part1(String ignored) {
    throw new UnsupportedOperationException("Day 05 part 1 is not implemented");
  }

  private static long part2(String input) {
    Almanac fileParser = parse(input);
    List<Long> seedNumbers = fileParser.seedNumbers;
    List<Layer> converterLayers = fileParser.converterLayers;

    List<Range> locationRanges = new ArrayList<>();
    List<Range> inputRanges = new ArrayList<>();

    for (int i = 0; i < seedNumbers.size(); i += 2) {

      Range inputRange = new Range(seedNumbers.get(i), seedNumbers.get(i) + seedNumbers.get(i + 1));
      inputRanges.add(inputRange);

      // feed each input range through each layer
      for (Layer layer : converterLayers) {

        // feed a range through a layer and use as input for next layer
        inputRanges = layer.feedThrough(inputRanges);
      }

      // add to locationRanges and go to next input
      for (Range resultRange : inputRanges) {
        locationRanges.add(resultRange);
      }

      inputRanges = new ArrayList<>();
    }

    long result = Long.MAX_VALUE;
    for (Range locRange : locationRanges) {
      result = Math.min(result, locRange.start);
    }

    return result;
  }

  private record Almanac(List<Long> seedNumbers, List<Layer> converterLayers) {}

  private static Almanac parse(String input) {
    List<Long> seedNumbers = new ArrayList<>();
    List<Layer> converterLayers = new ArrayList<>();

    Layer currentConverterLayer = null;

    for (String line : input.lines().toList()) {

      if (line.isEmpty()) continue;

      // first line is seeds
      if (line.startsWith("seeds:")) {
        for (String num : line.split(":")[1].trim().split(" ")) {
          seedNumbers.add(Long.parseLong(num));
        }
        continue;
      }

      // map description line
      if (!Character.isDigit(line.charAt(0))) {

        currentConverterLayer = new Layer();

        converterLayers.add(currentConverterLayer);
        continue;
      }

      // Otherwise Map-Number line: Construct Ranges and attach them as RangeMap to ConverterLayer

      String[] parts = line.split(" ");

      Long sourceIntervalStart = Long.parseLong(parts[1]);
      Long destIntervalStart = Long.parseLong(parts[0]);
      Long intervalSize = Long.parseLong(parts[2]);

      RangeMap map = new RangeMap(sourceIntervalStart, destIntervalStart, intervalSize);

      if (currentConverterLayer == null) {
        throw new IllegalArgumentException("Expected a map header before the first range");
      }
      currentConverterLayer.addRangeMap(map);
    }
    return new Almanac(seedNumbers, converterLayers);
  }

  private static class Layer {

    private List<RangeMap> rangeMaps = new ArrayList<>();

    void addRangeMap(RangeMap rangeMap) {
      this.rangeMaps.add(rangeMap);
    }

    // apply this layers RangeMaps to an every input Range given
    List<Range> feedThrough(List<Range> inputRanges) {

      // if a range has been consumed by a map, it doesnt need to be processed by the other maps
      List<Range> passThrough = new ArrayList<>();

      for (RangeMap rangeMap : rangeMaps) {

        List<Range> toProcess = new ArrayList<>();

        while (!inputRanges.isEmpty()) {

          // get last input Range
          Range inputRange = inputRanges.get(inputRanges.size() - 1);
          inputRanges.remove(inputRanges.size() - 1);

          // apply the current map to the range
          List<Range> newRanges = inputRange.intersectRange(rangeMap.sourceRange);

          Range below = newRanges.get(0);
          Range intersection = newRanges.get(1);
          Range above = newRanges.get(2);

          // non-altered ranges go to next map in layer
          if (below.end > below.start) {
            toProcess.add(below);
          }

          // intersection ranges to next layer directly
          if (intersection.end > intersection.start) {

            Range mappedRange =
                new Range(
                    intersection.start - rangeMap.sourceRange.start + rangeMap.destRange.start,
                    intersection.end - rangeMap.sourceRange.start + rangeMap.destRange.start);

            passThrough.add(mappedRange);
          }

          // non-altered go to next map in layer
          if (above.end > above.start) {
            toProcess.add(above);
          }
        }

        inputRanges = toProcess;
      }

      // whatever made it through the layer (changed or unchanged) will be returned
      for (Range leftover : inputRanges) {
        passThrough.add(leftover);
      }

      return passThrough;
    }
  }

  private record Range(long start, long end) {
    List<Range> intersectRange(Range inputRange) {

      List<Range> newRanges = new ArrayList<>();

      Range lowPart = new Range(this.start, Math.min(inputRange.start, this.end));
      Range intersection =
          new Range(Math.max(this.start, inputRange.start), Math.min(this.end, inputRange.end));
      Range highPart = new Range(Math.max(this.start, inputRange.end), this.end);

      newRanges.add(lowPart);
      newRanges.add(intersection);
      newRanges.add(highPart);

      return newRanges;
    }
  }

  private record RangeMap(Range sourceRange, Range destRange) {
    RangeMap(long sourceStart, long destStart, long length) {
      this(new Range(sourceStart, sourceStart + length), new Range(destStart, destStart + length));
    }
  }
}
