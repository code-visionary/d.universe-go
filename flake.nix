{
  description = "Development environment for d.universe-go";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-25.11";
    flake-utils.url = "github:numtide/flake-utils";
    # Pinned to the last nixpkgs revision shipping golangci-lint v1.64.8,
    # matching `.github/workflows/ci.yml` and the v1 `.golangci.yml` schema
    # (newer nixpkgs releases ship golangci-lint v2).
    nixpkgs-golangci-lint.url = "github:NixOS/nixpkgs/d83a433ff92e5b9eea2b9680cc20f700373e39cd";
  };

  outputs = {
    nixpkgs,
    nixpkgs-golangci-lint,
    flake-utils,
    ...
  }:
    flake-utils.lib.eachDefaultSystem (system: let
      pkgs = import nixpkgs {
        inherit system;
      };
      golangci-lint = (import nixpkgs-golangci-lint {inherit system;}).golangci-lint;
    in {
      devShells.default = pkgs.mkShell {
        packages = [
          pkgs.go_1_24
          pkgs.gnumake
          golangci-lint
        ];

        shellHook = ''
          echo "d.universe-go dev shell loaded"
          echo "  $(go version)"
          echo "  $(golangci-lint --version)"
          echo "  $(make --version | sed -n '1p')"
        '';
      };
    });
}
