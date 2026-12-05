{
  description = "Terminal drawing tool for boxes, arrows, tables and mockups, saved as plain text";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forEach = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
      # A flake has no tag to read, so the version is the commit it was
      # built from, as asciidraw --version prints it.
      version = "git-${self.shortRev or self.dirtyShortRev or "unknown"}";
    in
    {
      # nix run github:wkoszek/asciidraw
      # nix profile install github:wkoszek/asciidraw
      packages = forEach (pkgs: rec {
        asciidraw = pkgs.callPackage ./nix/package.nix { inherit version; };
        default = asciidraw;
      });

      # For a NixOS or home-manager configuration: nixpkgs.overlays = [ asciidraw.overlays.default ];
      overlays.default = final: prev: {
        asciidraw = final.callPackage ./nix/package.nix { inherit version; };
      };

      formatter = forEach (pkgs: pkgs.nixfmt);
    };
}
