_run-java $year $day $part="":
    @bash scripts/validate.sh part "$part"
    @javac -d "years/$year/java/target/classes" -sourcepath "years/$year/java/src/main/java" \
        "years/$year/java/src/main/java/com/klapperking/aoc/day$day/Main.java" </dev/null
    @java -cp "years/$year/java/target/classes" "com.klapperking.aoc.day$day.Main" {{part}}

fmt-java:
    bash scripts/for-years.sh java find src/main/java -name '*.java' -exec google-java-format --replace {} +

check-java:
    bash scripts/for-years.sh java find src/main/java -name '*.java' -exec google-java-format --dry-run --set-exit-if-changed {} +
    bash scripts/for-years.sh java find src/main/java -name '*.java' -exec javac --release 21 -Xlint:all -Werror -d target/classes {} +
