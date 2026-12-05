# For Nix without flakes: nix-build, or nix-env -if . to install.
{
  pkgs ? import <nixpkgs> { },
}:
pkgs.callPackage ./nix/package.nix { }
