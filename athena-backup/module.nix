# Nightly backup of ZFS datasets to another pool in the same machine.
#   dest: where the copies go
#   trees, only: { "<dataset>" = "<name of its copy>"; }, with and without the datasets below it
{ dest, trees ? { }, only ? { } }:
{ pkgs, lib, config, ... }:
let
  athena-backup = pkgs.writeShellApplication {
    name = "athena-backup";
    runtimeInputs = [ config.boot.zfs.package pkgs.sanoid pkgs.coreutils pkgs.gnugrep ];
    text = builtins.readFile ./athena-backup.sh;
  };
in
{
  systemd.services.athena-backup = {
    description = "Copy ${lib.concatStringsSep " and " (lib.attrNames (trees // only))} to ${dest}";
    after = [ "zfs.target" ];
    # a rebuild must not stop or start a copy
    restartIfChanged = false;
    serviceConfig = {
      Type = "oneshot";
      StateDirectory = "athena-backup";
      Nice = 10;
      ExecStart = lib.escapeShellArgs ([ "${athena-backup}/bin/athena-backup" dest ]
        ++ lib.mapAttrsToList (src: name: "tree:${src}=${name}") trees
        ++ lib.mapAttrsToList (src: name: "only:${src}=${name}") only);
    };
  };
  systemd.timers.athena-backup = {
    wantedBy = [ "timers.target" ];
    timerConfig = {
      OnCalendar = "02:00"; # after the 01:15 database dumps
      Persistent = true;
    };
  };

  # sanoid must not add its own snapshots to the copies
  services.sanoid.templates.unmanaged = { autosnap = false; autoprune = false; };
  services.sanoid.datasets.${dest} = { useTemplate = [ "unmanaged" ]; recursive = true; };

  # There is no mail or push here, so say it at login.
  programs.bash.interactiveShellInit = ''
    if [ -z "$(${pkgs.findutils}/bin/find /var/lib/athena-backup/last-good -mmin -2160 2>/dev/null)" ]; then
      echo "WARNING: no complete backup to ${dest} in the last 36 hours. See: systemctl status athena-backup"
    fi
  '';
}
