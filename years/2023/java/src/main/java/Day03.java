import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

public class Day03 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day03::part1, Day03::part2);
  }

  private static long part1(String input) {
    Schematic s = parse(input);
    long result = 0;
    for (EnginePart part : s.parts) {

      for (int rowPos = part.rowIndex - 1; rowPos <= part.rowIndex + 1; rowPos++) {

        if ((rowPos < 0) || (rowPos > s.lineLength)) {
          continue;
        }

        for (int colPos = part.colIndexLeftBound - 1;
            colPos <= part.colIndexRightBound + 1;
            colPos++) {

          if ((colPos < 0) || (colPos > s.lineLength)) {
            continue;
          }

          // look for a symbol
          for (SpecialChar special : s.specials) {

            if ((special.rowPos == rowPos) & (special.colPos == colPos)) {
              part.used = true;
              break;
            }
          }
        }
      }
    }
    for (EnginePart part : s.parts) {

      if (part.used) {
        result += Integer.parseInt(part.numberString);
      }
    }
    return result;
  }

  private static long part2(String input) {
    Schematic s = parse(input);
    long result = 0;

    List<EnginePart> gear = new ArrayList<>();

    for (SpecialChar special : s.specials) {

      // ignore everything that cant be a gear
      if (!special.valueString.equals("*")) {
        continue;
      }

      // if it can be a gear, check if there are exactly 2 part around it.
      for (int rowPos = special.rowPos - 1; rowPos <= special.rowPos + 1; rowPos++) {

        if ((rowPos < 0) || (rowPos > s.lineLength)) {
          continue;
        }

        for (int colPos = special.colPos - 1; colPos <= special.colPos + 1; colPos++) {

          if ((colPos < 0) || (colPos > s.lineLength)) {
            continue;
          }

          for (EnginePart part : s.parts) {

            if (rowPos == part.rowIndex) {

              if ((colPos >= part.colIndexLeftBound) & (colPos <= part.colIndexRightBound)) {

                if (!gear.contains(part)) {
                  gear.add(part);
                  break;
                }
              }
            }
          }
        }
      }

      if (gear.size() == 2) {
        result +=
            (Integer.parseInt(gear.get(0).numberString)
                * Integer.parseInt(gear.get(1).numberString));
      }
      gear = new ArrayList<>();
    }
    return result;
  }

  private record SpecialChar(int rowPos, int colPos, String valueString) {}

  private record Schematic(int lineLength, List<EnginePart> parts, List<SpecialChar> specials) {}

  private static Schematic parse(String input) {

    int lineLength = input.split("\n")[0].length();

    int rowIndex = 0;
    int colIndex = 0;

    List<EnginePart> parts = new ArrayList<>();
    EnginePart currentEnginePart = null;

    List<SpecialChar> specials = new ArrayList<>();

    for (String line : input.split("\n")) {

      for (String character : line.split("")) {

        // Account for Wrap-Around , If at last position of column, the part is complete as well
        if ((colIndex == 0) && (currentEnginePart != null)) {
          parts.add(currentEnginePart);
          currentEnginePart = null;
        }

        // if its a digit, try to make an engine part
        if (Character.isDigit(character.charAt(0))) {

          if (currentEnginePart == null) {
            currentEnginePart = new EnginePart();
          }

          currentEnginePart.addDigit(rowIndex, colIndex, character);

          // if not a digit and part exists, part is complete
        } else {

          if (currentEnginePart != null) {
            parts.add(currentEnginePart);
            currentEnginePart = null;
          }
        }

        // if character is not . it must be a special, so save it
        if ((!character.equals(".")) & (!Character.isDigit(character.charAt(0)))) {

          SpecialChar special = new SpecialChar(rowIndex, colIndex, character);
          specials.add(special);
        }

        colIndex += 1;
      }

      colIndex = 0;
      rowIndex += 1;
    }

    return new Schematic(lineLength, parts, specials);
  }

  private static class EnginePart {

    public boolean used = false;

    public int colIndexLeftBound = -1;
    public int colIndexRightBound;

    public int rowIndex;

    public String numberString = "";

    public void addDigit(int row, int col, String digitString) {

      this.rowIndex = row;

      if (colIndexLeftBound == -1) {
        colIndexLeftBound = col;
      }

      this.colIndexRightBound = col;

      this.numberString += digitString;
    }
  }
}
