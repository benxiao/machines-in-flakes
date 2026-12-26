# nix build .#checks.x86_64-linux.athena-backup
{ pkgs }:
pkgs.testers.runNixOSTest {
  name = "athena-backup";
  nodes.machine = { ... }: {
    imports = [ (import ./module.nix { dest = "disk/backup"; trees = { "fast/apps" = "apps"; }; only = { "osdisk/root" = "root"; }; }) ];
    networking.hostId = "deadbeef";
    boot.supportedFilesystems = [ "zfs" ];
    virtualisation.emptyDiskImages = [ 1024 1024 1024 ];
    systemd.timers.athena-backup.enable = false;
    services.sanoid = {
      enable = true;
      templates.production = { hourly = 24; daily = 7; autosnap = true; autoprune = true; };
      datasets."disk" = { useTemplate = [ "production" ]; recursive = true; };
      datasets."fast" = { useTemplate = [ "production" ]; recursive = true; };
    };
  };
  testScript = ''
    def snaps(ds, what="nightly"):
        return machine.succeed(f"zfs list -H -t snapshot -d 1 -o name -s creation {ds} | grep @{what} || true").split()

    def backup():
        machine.succeed("sleep 1; systemctl reset-failed; systemctl start athena-backup")

    machine.wait_for_unit("multi-user.target")
    machine.succeed("systemctl stop sanoid.timer")
    machine.succeed(
        "zpool create fast /dev/vdb && zpool create osdisk /dev/vdc && zpool create disk /dev/vdd",
        "zfs create fast/apps && zfs create -o recordsize=512K fast/apps/photos && zfs create fast/apps/db && zfs create osdisk/root && zfs create osdisk/root/layer",
        "head -c 40M /dev/urandom > /fast/apps/photos/a; echo one > /fast/apps/db/f; echo os > /osdisk/root/f",
        "zfs snapshot fast/apps/photos@2025-02-23",
    )
    assert "WARNING" in machine.succeed("bash -ic true 2>/dev/null")

    with subtest("first copy"):
        backup()
        for ds in ["apps", "apps/photos", "apps/db", "root"]:
            assert len(snaps(f"disk/backup/{ds}")) == 1, ds
            assert machine.succeed(f"zfs get -H -o value mounted disk/backup/{ds}").strip() == "no"
        machine.fail("zfs list disk/backup/root/layer")
        assert snaps("osdisk/root/layer") == []
        assert "WARNING" not in machine.succeed("bash -ic true 2>/dev/null")

    with subtest("sanoid leaves the copies alone, and the next copy still works"):
        machine.succeed("systemctl start --wait sanoid.service")
        assert snaps("disk", "autosnap") and snaps("fast/apps/db", "autosnap")
        for ds in ["", "/apps", "/apps/db", "/root"]:
            assert snaps("disk/backup" + ds, "autosnap") == [], ds
        machine.succeed("echo two > /fast/apps/db/f; zfs create fast/apps/new; echo n > /fast/apps/new/f")
        backup()
        assert snaps("disk/backup/apps/db", "autosnap") == []
        assert len(snaps("disk/backup/apps/new")) == 1

    with subtest("old snapshots go, others stay"):
        for i in range(31):
            machine.succeed(f"echo {i} > /fast/apps/db/f")
            backup()
        assert len(snaps("disk/backup/apps/db")) == 30
        assert len(snaps("fast/apps/db")) == 2 and len(snaps("osdisk/root")) == 2
        assert len(snaps("fast/apps/photos", "2025")) == 1

    with subtest("a copy can be read back"):
        last = snaps("disk/backup/apps/db")[-1]
        machine.succeed(f"zfs clone -o readonly=on -o mountpoint=/restore {last} disk/restore && grep -x 30 /restore/f")
        machine.succeed("zfs send -R $(zfs list -H -t snapshot -d 1 -o name -S creation disk/backup/apps/photos | head -1) | zfs receive -u fast/back",
                        "zfs set readonly=off mountpoint=/back fast/back; zfs mount fast/back || true; cmp /back/a /fast/apps/photos/a")

    with subtest("a copy that no longer matches is reported and not overwritten"):
        machine.succeed("rm /var/lib/athena-backup/last-good; zfs destroy -r fast/apps/new; zfs create fast/apps/new; echo x > /fast/apps/new/f")
        before = snaps("disk/backup/apps/new")
        for _ in range(4):
            machine.fail("sleep 1; systemctl reset-failed; systemctl start athena-backup")
        assert snaps("disk/backup/apps/new") == before
        assert len(snaps("disk/backup/apps/db")) == 30, "the other datasets are still copied"
        assert len(snaps("fast/apps/db")) == 2
        machine.fail("test -e /var/lib/athena-backup/last-good")
        machine.succeed("zfs destroy -r fast/apps/new")
        backup()

    with subtest("a missing disk is reported and leaves no snapshots behind"):
        machine.succeed("zfs destroy disk/restore; zpool export disk")
        n = len(snaps("fast/apps/db"))
        machine.fail("systemctl start athena-backup")
        assert len(snaps("fast/apps/db")) == n
        machine.succeed("zpool import disk")
        backup()
  '';
}
