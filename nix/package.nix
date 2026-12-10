# asciidraw, built from this checkout. flake.nix and default.nix both call
# this file. When go.mod or go.sum change, vendorHash must change too:
# make nixcheck builds this in Docker and prints the hash to use.
{
  lib,
  buildGoModule,
  installShellFiles,
  version ? "dev",
}:

buildGoModule {
  pname = "asciidraw";
  inherit version;

  # Only what the build and the tests read, so a local binary, dist/ or
  # an untracked folder never ends up in the store.
  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      (lib.fileset.fileFilter (file: file.hasExt "go") ../.)
      ../go.mod
      ../go.sum
      ../asciidraw.1
      ../cmd/asciidraw/library # embedded with go:embed
    ];
  };

  # The repo root has no Go package; the program lives in cmd/asciidraw.
  subPackages = [ "cmd/asciidraw" ];

  vendorHash = "sha256-1aPEDdlP4kNQYmLF0GUll4q7dNPOYCcuhYnYVofLDrg=";

  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ];

  nativeBuildInputs = [ installShellFiles ];

  postInstall = ''
    installManPage asciidraw.1
  '';

  meta = {
    description = "Terminal drawing tool for boxes, arrows, tables and mockups, saved as plain text";
    homepage = "https://github.com/wkoszek/asciidraw";
    license = lib.licenses.bsd2;
    mainProgram = "asciidraw";
    platforms = lib.platforms.unix;
  };
}
