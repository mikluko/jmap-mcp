{
  description = "JMAP and Sieve MCP server";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";

  outputs =
    { self, nixpkgs }:
    let
      inherit (nixpkgs) lib;

      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      forSystems = f: lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});

      # serverInfo names the commit: a flake sees no tags to name a release by.
      version = self.shortRev or self.dirtyShortRev or "unknown";
    in
    {
      packages = forSystems (pkgs: {
        default = pkgs.callPackage ./nix/package.nix { inherit version; };
      });

      overlays.default = final: _: {
        jmap-mcp = final.callPackage ./nix/package.nix { inherit version; };
      };

      nixosModules.default = import ./nix/module.nix self;

      checks = forSystems (
        pkgs:
        {
          package = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
        }
        // lib.optionalAttrs pkgs.stdenv.isLinux {
          module = pkgs.testers.runNixOSTest (import ./nix/module-test.nix self);
        }
      );

      formatter = forSystems (pkgs: pkgs.nixfmt-tree);
    };
}
