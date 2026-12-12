# The module starts the server, which answers /health without a JMAP server
# behind it, and passes the flags it is given.
self: {
  name = "jmap-mcp-module";

  nodes.machine =
    { pkgs, ... }:
    {
      imports = [ self.nixosModules.default ];
      environment.systemPackages = [ pkgs.curl ];
      services.jmap-mcp = {
        enable = true;
        sessionURL = "https://mail.example.invalid/jmap/session";
        enableSieve = true;
        attachmentURLTTL = "90s";
      };
    };

  testScript = ''
    machine.wait_for_unit("jmap-mcp.service")
    machine.wait_for_open_port(8080)
    machine.succeed("curl -sf http://127.0.0.1:8080/health")
    machine.succeed("systemctl show -p ExecStart jmap-mcp.service | grep -- -enable-sieve")
    machine.succeed("systemctl show -p ExecStart jmap-mcp.service | grep -- -attachment-url-ttl=90s")
    machine.fail("systemctl show -p ExecStart jmap-mcp.service | grep -- -enable-send")
  '';
}
