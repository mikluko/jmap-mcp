# go.mod wants go 1.27, newer than nixpkgs 26.05's default go.
{
  lib,
  buildGo127Module,
  version,
}:
buildGo127Module {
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

  vendorHash = "sha256-+HYox6tFEUOR8uqLqSS/oZLOfj0DZyYJrVneChPa0yk=";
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
