import java.io.IOException;

public class Day01 {
  public static void main(String[] args) throws IOException {
    Runner.run(args, Day01::part1, Day01::part2);
  }

  private static long part1(String input) {
    return input.lines().mapToInt(line -> calibration(line.replaceAll("[^0-9]", ""))).sum();
  }

  private static long part2(String input) {
    return input.lines().mapToInt(line -> calibration(filterNonDigits(line))).sum();
  }

  private static int calibration(String digits) {
    return Integer.parseInt("" + digits.charAt(0) + digits.charAt(digits.length() - 1));
  }

  private static String filterNonDigits(String input) {

    String[] digitWords = {
      "zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"
    };

    StringBuilder result = new StringBuilder();
    StringBuilder considerStack = new StringBuilder();

    int index = 0;
    while (index < input.length()) {
      char currentChar = input.charAt(index);

      if (Character.isDigit(currentChar)) {
        result.append(currentChar);
      } else {
        considerStack.append(currentChar);
      }

      // if stack contains a word-representation of a digit, convert to digit and remove from stack
      if (considerStack.toString().length() >= 3) {

        for (int i = 0; i < digitWords.length; i++) {

          if (considerStack.toString().contains(digitWords[i])) {
            result.append(Integer.toString(i));

            // keep the last character of a found digit word-repr, since it could be used as 0th
            // char in next word-repr
            considerStack.delete(0, considerStack.length() - 1);
          }
        }
      }

      index += 1;
    }
    return result.toString();
  }
}
