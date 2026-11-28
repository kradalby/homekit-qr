{
  description = "homekit-qr - HomeKit setup codes and QR codes in Go";

  # Inputs are tack pins (.tack/pins.toml); `tack update` moves them. These
  # placeholders only let a plain flake `follows` them (see nix.md).
  inputs = {
    empty = {
      url = "file+https://raw.githubusercontent.com/NixOS/nixpkgs/619c39f6eac5d1ed6b8f073a9414baf7034b2356/nixos/tests/empty-file";
      flake = false;
    };
    nixpkgs.follows = "empty";
    go.follows = "empty";
    flake-utils.follows = "empty";
  };

  outputs =
    { ... }@args:
    let
      inputs = (import ./.tack) {
        overrides = args.tackOverrides or { };
        flakeInputs = args;
      };
      inherit (inputs) nixpkgs flake-utils;
      kn = inputs.kranix.lib;
      callApp = pkgs: kn.callGoApp pkgs inputs.go ./package.nix { };
    in
    # eachDefaultSystem still lists x86_64-darwin, which nixpkgs 26.11 dropped:
    # evaluating any output for it throws.
    flake-utils.lib.eachSystem [ "x86_64-linux" "aarch64-linux" "aarch64-darwin" ] (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        homekit-qr = callApp pkgs;
        common = {
          inherit pkgs;
          root = ./.;
          pname = "homekit-qr";
          inherit (homekit-qr) vendorHash;
          # go.dev's newest Go; nixpkgs lags it.
          goSource = inputs.go;
          package = homekit-qr;
        };
        tools = kn.goDevTools common;
      in
      {
        formatter = kn.formatter common;

        # A library: nothing is exported. build runs the tests too (package.nix
        # keeps doCheck on).
        checks = {
          build = homekit-qr;
          golangci-lint = kn.goLint common;
          formatting = kn.goFormat common;
        };

        devShells.default = pkgs.mkShell {
          packages = [
            tools.go
            tools.golangci-lint
            tools.gofumpt
            tools.gopls
            tools.gotools
            pkgs.prek
          ];
          # A go.mod ahead of the pinned Go must fail, not fetch a toolchain.
          env.GOTOOLCHAIN = "local";
        };
      }
    );
}
