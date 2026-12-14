java year day file part="both": (run year day file part "java")

_run-java $year $day $part="":
    #!/usr/bin/env bash
    set -eu
    cd "years/$year/java"
    javac -d target/classes -sourcepath src/main/java "src/main/java/com/klapperking/aoc/day$day/Main.java" </dev/null
    exec java -cp target/classes "com.klapperking.aoc.day$day.Main" ${part:+"$part"}
