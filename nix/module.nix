# services.jmap-mcp: the server in http mode, where each request brings its
# own JMAP token and the JMAP server is the only check on it.
self:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.services.jmap-mcp;
in
{
  options.services.jmap-mcp = {
    enable = lib.mkEnableOption "the JMAP MCP server in http mode";
    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      defaultText = lib.literalExpression "jmap-mcp.packages.\${system}.default";
      description = "The jmap-mcp package.";
    };
    listen = lib.mkOption {
      type = lib.types.str;
      default = "127.0.0.1:8080";
      description = ''
        The address the HTTP server listens on. Over a loopback address it
        answers MCP requests with a Host of localhost alone, so a reverse
        proxy there sets that Host and passes the original in
        X-Forwarded-Host.
      '';
    };
    sessionURL = lib.mkOption {
      type = lib.types.str;
      example = "https://mail.example.com/jmap/session";
      description = "The JMAP session endpoint.";
    };
    enableSend = lib.mkEnableOption "the email_submission_set tool";
    enableSieve = lib.mkEnableOption "the Sieve tools";
    externalURL = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      description = "The external base URL of signed attachment links; derived from each request when null.";
    };
    attachmentURLTTL = lib.mkOption {
      type = lib.types.str;
      default = "5m";
      example = "15m";
      description = "How long a signed attachment link works, as a Go duration of at least 1s.";
    };
    environmentFile = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      description = ''
        A file of environment variables read by systemd, for
        ATTACHMENT_URL_SECRET, the secret that seals attachment links.
        Without it the links are unavailable.
      '';
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.jmap-mcp = {
      description = "JMAP MCP server";
      wantedBy = [ "multi-user.target" ];
      wants = [ "network-online.target" ];
      after = [ "network-online.target" ];
      environment.JMAP_SESSION_URL = cfg.sessionURL;
      serviceConfig = {
        ExecStart = lib.escapeShellArgs (
          [
            (lib.getExe cfg.package)
            "-mode=http"
            "-listen=${cfg.listen}"
            "-attachment-url-ttl=${cfg.attachmentURLTTL}"
          ]
          ++ lib.optional cfg.enableSend "-enable-send"
          ++ lib.optional cfg.enableSieve "-enable-sieve"
          ++ lib.optional (cfg.externalURL != null) "-external-url=${cfg.externalURL}"
        );
        EnvironmentFile = lib.optional (cfg.environmentFile != null) cfg.environmentFile;
        Restart = "on-failure";
        DynamicUser = true;
        CapabilityBoundingSet = "";
        LockPersonality = true;
        MemoryDenyWriteExecute = true;
        NoNewPrivileges = true;
        PrivateDevices = true;
        PrivateTmp = true;
        ProtectClock = true;
        ProtectControlGroups = true;
        ProtectHome = true;
        ProtectHostname = true;
        ProtectKernelLogs = true;
        ProtectKernelModules = true;
        ProtectKernelTunables = true;
        ProtectSystem = "strict";
        RestrictAddressFamilies = [
          "AF_INET"
          "AF_INET6"
        ];
        RestrictNamespaces = true;
        RestrictRealtime = true;
        SystemCallArchitectures = "native";
        SystemCallFilter = [ "@system-service" ];
      };
    };
  };
}
