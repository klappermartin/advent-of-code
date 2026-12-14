{
  pkgs,
  inputs,
  ...
}:
let
  pkgs-unstable = import inputs.nixpkgs-unstable { system = pkgs.stdenv.system; };
in
{
  difftastic.enable = true;

  packages = [
    pkgs-unstable.aoc-cli
    pkgs-unstable.git
    pkgs-unstable.just
    pkgs-unstable.secretspec
    pkgs.python313
    pkgs.uv
    pkgs-unstable.ruff
    pkgs-unstable.basedpyright
    pkgs-unstable.refurb
    pkgs-unstable.python3Packages.vulture
    pkgs-unstable.python3Packages.radon
    pkgs-unstable.golangci-lint
    pkgs-unstable.google-java-format
  ];

  languages.go.enable = true;

  languages.java = {
    enable = true;
    jdk.package = pkgs.jdk21;
    maven.enable = true;
  };

  languages.rust = {
    enable = true;
    channel = "nightly";
    components = [
      "rustc"
      "cargo"
      "clippy"
      "rustfmt"
      "rust-analyzer"
    ];
  };

}
