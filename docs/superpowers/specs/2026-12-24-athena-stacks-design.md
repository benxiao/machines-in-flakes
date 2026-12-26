# athena: one stacks repo, one apps dataset, one-command recovery

Date: 2026-12-24. Status: awaiting review. Nothing here has been applied.

## Why

athena's system pool (`zroot`) is one unmirrored 2 TB NVMe, 94% full and outside
sanoid. If it dies we lose every compose file and `.env`, live Nextcloud, Frigate,
the Sonarr/Plex/qBittorrent configs, all Docker named volumes, `/home`, and the
Postgres behind filebrowser and FPV Manager. The nightly Postgres dumps are on the
same drive. Compose files are spread over 15 folders, none with a git remote.

## Goals

1. Every compose file and hand-written config lives in one git repo.
2. All app data lives in one ZFS dataset tree, snapshotted atomically by one command.
3. Losing the system drive loses no app data, and at most about an hour of `/home`.
4. Recovery is: fit a drive, boot a USB stick, run one command, confirm.
5. Recovery has been rehearsed before we call it done.

**Non-goals:** surviving fire, theft or loss of the whole machine; making dante a
replica (it stays idle by choice); high availability; upgrading app versions.

**Anti-goals:** an app starting on empty or stale data without anyone noticing; a
recovery command that can erase a data disk; passwords in git.

## Approaches considered

| Approach | Trade-off |
|---|---|
| Replicate everything on `zroot` as it is | Least change, but apps stay on the unmirrored drive and files stay scattered |
| **One repo, apps on `blue2t`, replicated to `c7`** | **Chosen.** A migration, but afterwards the system drive holds no app data |
| Mirror the system drive | Covers a dead drive, not mistakes or bad upgrades. Good later addition |
| Per-app backup tool | Portable, but each new service needs its own setup |

**One repo, not one compose project.** Prefixes would solve the name collisions
(`redis`, `grafana`, `prometheus`), but apps address each other by service name, so
renaming means changing app settings as well. One project also means one `down` stops
everything. Each app keeps its own file in the shared repo.

## Design

### Repo: `/apps/stacks`

One folder per existing stack, same names: `ai-memory dokuwiki duckdns frigate immich
iperf3 minio nextcloud node_exporter nut portrainer project-nomad qbittorrent-nox
redis sonarr`. Each compose file sets `name:` to its current project name, so
networks keep their names.

- The repo holds compose files and hand-written config: Caddyfile, `prometheus.yml`,
  Nomad's proxy config, Frigate's `config.yml` and the front-yard tracker code.
- Passwords move to a gitignored `.env` beside each compose file, with a committed
  `.env.example`. Today they are inline in duckdns, minio, nextcloud, nut and
  frigate, and Frigate's `config.yml` contains 6 inline camera logins.
- History starts fresh, because the old repos' history contains those passwords. The
  old folders stay in `/home` as an archive.
- `bin/lock-images` records the exact image digest each container runs, and
  `bin/up-all` starts every stack. These two scripts exist for recovery; daily work
  is plain `docker compose` in the app's folder.

### Data: `blue2t/apps`

`blue2t` is a mirrored SSD pool that already holds Immich.

| Dataset | Mounted at | Holds |
|---|---|---|
| `blue2t/apps` | `/apps` | parent only |
| `blue2t/apps/stacks` | `/apps/stacks` | the repo and `.env` files |
| `blue2t/apps/immich` | `/apps/immich` | renamed from `blue2t/immich`; instant, keeps snapshots |
| `blue2t/apps/nextcloud` | `/apps/nextcloud` | from `zroot/nextcloud` |
| `blue2t/apps/<stack>` | `/apps/<stack>` | one per other stack with data |
| `blue2t/apps/postgres` | `/var/lib/postgresql` | native Postgres |
| `blue2t/apps/postgres-dumps` | `/var/backup/postgresql` | nightly dumps |
| `blue2t/apps/{fpv-manager,filebrowser,kanban,stl-review}` | `/var/lib/<name>` | native services' files |

The native services keep their paths, so their settings don't change. This adds about
245 GB (Nextcloud 184, FPV videos 30, filebrowser 5, the rest small) and takes
`blue2t` from 71% to about 85%.

Staying put: movies, TV, books and `c7/nomad` on `c7`; audiobooks on `blue2t`;
`/torrents` and `/private` on `zroot`. Frigate recordings (96 GB) move to
`c7/frigate` and are not backed up.

### Never start on the wrong data

- `/docker` is currently mounted from `zroot`, `c7` and `tm1t` at once. The two old
  copies are set to not mount automatically.
- Docker, Postgres and the four native services refuse to start unless their dataset
  is really mounted.
- Binds to `c7` use `create_host_path: false`, so a missing pool is an error, not an
  empty folder.
- Backup copies have no mountpoint.

### Backups

| Source | Target | How often | Kept on target |
|---|---|---|---|
| `blue2t/apps` (recursive, atomic) | `c7/backup/apps` | hourly | 48 hourly, 30 daily, 6 monthly |
| `zroot/root` (OS and `/home`) | `c7/backup/root` | hourly | same |
| `zroot/torrents`, `zroot/private` | `exos12/backup/*` | nightly | 7 daily |

`zroot` itself keeps only 4 hourly and 2 daily snapshots of root and 2 daily of
media, because it is short of space. Image layers are never snapshotted; doing so
blocks Docker from deleting images. A check fails, and login prints a warning, when
the newest copy is over 3 hours old (36 for media).

### Recovery

`athena-recover <disk>` ships on a USB stick built from this flake:

1. Show the disk's model, serial and size. Refuse if it belongs to any ZFS pool, is
   mounted, or is too small. Continue only when the serial is typed in.
2. Partition it, giving boot and swap their current UUIDs, instead of relying on today's fixed `/dev/nvme0n1` names, which
   can change when a drive is swapped.
3. Restore `zroot/root` from the newest `c7/backup/root` snapshot.
4. Drop the restored Docker image store, which refers to layers that were not backed
   up. No app data lives there any more.
5. Install the bootloader, export the pools and ask for a reboot.
6. On first boot, `up-all --locked` starts every stack from its recorded image.
   This step needs internet, to download the images.

`athena-recover media` then copies `/torrents` and `/private` back while everything
else runs. qBittorrent stays off until `/torrents` is mounted.

**Change from what we discussed:** this restores the saved system instead of
reinstalling NixOS from the flake. A reinstall would lose login passwords, SSH host
keys and the Tailscale identity. Reinstalling is the documented fallback if the saved
system itself is broken.

If `blue2t` fails instead, the runbook covers restoring `c7/backup/apps` to a new
pool.

## My calls, worth checking

- Stale-backup warnings appear at login, since athena has no mail or push alerts.
- Kolibri and Kiwix were started by Nomad, not compose. The repo gets a
  recovery-only compose file for them.
- Old data stays in place until you approve deleting it, in a separate step.
- athena's ZFS `hostId` is the placeholder `00000000`. Recovery is written to cope,
  and changing it is a separate job.

## Done when

- Every app runs from `/apps/stacks`, and nothing running mounts `/home/rxiao/<app>`,
  `/docker`, `/nextcloud` or a named volume.
- One snapshot name exists, with one creation point, across all of `blue2t/apps`.
- A restore from `c7` has booted in the rehearsal, with Postgres and one app working.
