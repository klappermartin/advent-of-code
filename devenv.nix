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
  ];

  profiles = {
    go.module.languages.go.enable = true;
    java.module.packages = [ pkgs.jdk21 pkgs.maven ];
    python.module.packages = [ pkgs.python313 pkgs.uv ];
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
