# go.mod wants go 1.27, newer than nixpkgs 26.05's default go.
{
  lib,
  buildGo127Module,
  fetchurl,
  go_1_27,
  version,
}:
let
  # nixpkgs ships go 1.27.4, short of the standard library fixes in 1.27.5.
  go = go_1_27.overrideAttrs (_: rec {
    version = "1.27.5";
    src = fetchurl {
      url = "https://go.dev/dl/go${version}.src.tar.gz";
      hash = "sha256-cri6xmlmaxpycG8HA7q/iTbzFhg6/UzcR5rbKlmzR3k=";
    };
  });
in
buildGo127Module.override { inherit go; } {
  pname = "jmap-mcp";
  inherit version;

  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../go.mod
      ../go.sum
      (lib.fileset.fileFilter (f: f.hasExt "go") ../.)
      ../internal
    ];
  };

  vendorHash = "sha256-TCP6xXzcKBhz1CAarJKPMxJ1xKTJlcZFE2tnIOJa7VQ=";
  subPackages = [ "." ];
  env.CGO_ENABLED = "0";
  ldflags = [
    "-s"
    "-X main.version=${version}"
  ];

  meta = {
    description = "JMAP and Sieve MCP server";
    homepage = "https://sarak.sh/mikluko/jmap-mcp";
    mainProgram = "jmap-mcp";
  };
}
