{ config, lib, pkgs, ... }:

let
  cfg = config.services.mhz19b-esphome ;
in
{
  options.services.mhz19b-esphome = {
    enable = lib.mkEnableOption "mhz19b-esphome daemon";
    serialDevice = lib.mkOption {
      type = lib.types.str;
      default = "/dev/ttyUSB0";
      description = "the device of the sensor";
    };
    uniqueId = lib.mkOption {
      type = lib.types.str;
      default = "123";
      description = "uniqueId for this sensor";
    };
    listenAddress = lib.mkOption {
      type = lib.types.str;
      default = "127.0.0.1";
      description = "where to listen on";
    };
    passwordFile = lib.mkOption {
      type = lib.types.path;
      description = "file with password";
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services."mhz19b-esphome" = {
      wantedBy = [ "multi-user.target" ];
      after = [ "network.target" ];
      serviceConfig = {
        LoadCredential = [
          "MHZ19B_ESPHOME_PASSWORD:${cfg.passwordFile}"
        ];
        Restart = "always";
        DynamicUser = true;
        LockPersonality = true;
        MemoryDenyWriteExecute = true;
        DeviceAllow=cfg.serialDevice;
        ProtectSystem = "strict";
        RemoveIPC = true;
        SupplementaryGroups = [ "dialout" ];
        RestrictAddressFamilies = [ "AF_INET" "AF_INET6" ];
        RestrictNamespaces = true;
        RestrictSUIDSGID = true;
        SystemCallArchitectures = "native";
        ExecStart = ''
          ${pkgs.mhz19b-esphome}/bin/mhz19b-esphome \
            --uniqueId=${cfg.uniqueId} \
            --listenAddress=${cfg.listenAddress} \
            --serialDevice=${cfg.serialDevice}
        '';
      };
    };
  };
}