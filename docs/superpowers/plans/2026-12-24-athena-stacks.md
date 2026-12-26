# athena stacks migration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Put every athena app in one repo and one replicated dataset tree, with a rehearsed one-command system-drive recovery.

**Architecture:** Compose files move to `/apps/stacks`, data to `blue2t/apps/*`. sanoid snapshots the tree atomically and syncoid copies it to `c7/backup`. A USB image built from this flake restores `zroot/root` onto a new disk.

**Tech Stack:** NixOS 26.05 flake, OpenZFS, sanoid/syncoid, Docker Compose, bash.

**Spec:** `docs/superpowers/specs/2026-12-24-athena-stacks-design.md`

## Current scope

**Now:** Tasks 1 to 5, plus Task 7 Steps 1, 4, 5 and 6 (apps don't start unless their data is mounted). This gets app data off `zroot` and into one repo and one dataset tree.

**Parked until the user asks:** Task 6, Task 7 Steps 2 and 3, Tasks 8 to 11. Old data is not deleted while Task 11 is parked, except by the user.

**Backup direction (user, 2026-12-24), replaces the targets in Task 8 when it is unparked:** one daily incremental send of `blue2t/apps` to a single hard disk, `exos12/backup/apps`. With the `blue2t` mirror that makes 3 copies. Packages come back from `flake.nix`, so recovery leans on reinstalling from the flake, and Task 9 needs simplifying to match. Also send `zroot/root` (not its children) nightly to `exos12/backup/root`, confirmed by the user, because `/home`, login passwords, SSH host keys and the Tailscale identity are not in the flake. sanoid keeps 2 daily snapshots of it on `zroot`; `exos12` keeps 30 daily of both. The stale-backup limit becomes 36 hours.

**Starts when:** the user has finished freeing space on `zroot` and says go.

## Global Constraints

- **[root]** steps need sudo, which asks for a password: the user runs them in a terminal.
- One app at a time. The next starts only after the user has checked the last one.
- Never delete old data (`/home/rxiao/<app>`, `/docker`, `/nextcloud`, named volumes) before Task 11.
- Never run `docker compose down -v` or `docker volume prune`.
- Never `zfs unmount` or change the mountpoint of `c7/docker` or `tm1t/docker` while `/docker` is in use: three pools are stacked there.
- Compose project names stay exactly as they are today.
- No password in git, terminal output or commit messages.
- Copy with `rsync -aHAX --numeric-ids`.
- Stop if `zroot` has under 25 GB free or `blue2t` under 150 GB.

## Review Focus

1. A pool is missing at boot: apps must stay down, not start empty (Task 7).
2. The recovery target is a data disk: it must refuse before writing (Task 9).
3. An app writes during its copy: the final sync runs only after it stops (Task 4).
4. An `.env` password containing `$` or `#`: the app must get the same value as before (Task 3).
5. Backups silently stop: login must say so within 3 hours (Task 8).

---

### Task 1: Safety copy and `/docker` trap

**Produces:** `c7/backup/pre/{root,nextcloud,docker}` and stable boot and swap names.

- [ ] **Step 1 [root]: create the backup parent**
  `zfs create -o mountpoint=none -o canmount=off c7/backup`, then the same for `c7/backup/pre`.
- [ ] **Step 2 [root]: snapshot all three datasets at once**
  `zfs snapshot zroot/root@pre-apps zroot/nextcloud@pre-apps zroot/docker@pre-apps $(zfs list -Hro name zroot/docker | tail -n +2 | sed 's/$/@pre-apps/')`
- [ ] **Step 3 [root]: copy them** (about 550 GB, in tmux)
  `zfs send zroot/root@pre-apps | zfs receive -u c7/backup/pre/root`; the same for nextcloud; `zfs send -R zroot/docker@pre-apps | zfs receive -u -x mountpoint -o canmount=noauto c7/backup/pre/docker`
- [ ] **Step 4: verify**
  `zfs list -r -o name,refer,mounted c7/backup/pre` shows sizes near 358G, 184G and 5G, all unmounted.
- [ ] **Step 5: keep the snapshots** as a quick way back; `zroot` now has 940 GB free.
- [ ] **Step 6 [root]: disarm the old copies**
  For every dataset from `zfs list -Hro name c7/docker tm1t/docker`: `zfs set canmount=noauto <dataset>`. This doesn't unmount anything now.
- [ ] **Step 7: address boot and swap by UUID**, as wotan and dante do. No relabelling. In `flake.nix`: `bootDevice = "/dev/disk/by-uuid/31E8-3EA2"`, `swapDevice = "/dev/disk/by-uuid/146198a5-e767-452d-8746-089d48abed38"`. (Task 9 gives a replacement disk the same UUIDs, instead of labels.)
- [ ] **Step 8: build it** without switching.
- [ ] **Step 9 [root]: rebuild, reboot, verify**
  `findmnt /docker` lists only `zroot/docker`; `findmnt /boot` and `swapon --show` are correct; every container is back.
- [ ] **Step 10: commit** `athena: address boot and swap by UUID`

### Task 2: Create the dataset tree and repo

**Produces:** `/apps`, `/apps/stacks` (git, branch `main`) and one dataset per app.

- [ ] **Step 1 [root]:** `zfs create -o mountpoint=/apps blue2t/apps`, then children `stacks ai-memory dokuwiki duckdns frigate minio node_exporter nut portrainer project-nomad qbittorrent-nox redis sonarr`. Create `postgres postgres-dumps fpv-manager filebrowser kanban stl-review` with `canmount=noauto` for now. Use `recordsize=16K` for `postgres` and 128K elsewhere. Don't create `immich` or `nextcloud`; they arrive by rename and receive.
- [ ] **Step 2 [root]:** `zfs create c7/frigate`; `chown rxiao:users /apps /apps/stacks`.
- [ ] **Step 2b [root]:** in `flake.nix`, give sanoid `"c7/frigate"` a template with `autosnap = false; autoprune = false`, commit and rebuild. Otherwise the general `c7` rule would keep deleted recordings for months.
- [ ] **Step 3:** `git init -b main /apps/stacks` with a `.gitignore` of `.env`, `*.env`, `!.env.example`, `images.lock.yml`, `__pycache__/`.
- [ ] **Step 4: verify** `zfs list -r blue2t/apps` matches the list; `touch /apps/stacks/x && rm /apps/stacks/x` works.
- [ ] **Step 5: commit** `start the athena stacks repo`

### Task 3: Bring the compose files into the repo

**Files:** `/apps/stacks/<stack>/{docker-compose.yml,.env,.env.example}`, `/apps/stacks/tests/test-config.sh`

**Consumes:** the target paths in Task 4's table.

- [ ] **Step 1: write `tests/test-config.sh`.** For each stack it asserts:
  - `docker compose config -q` exits 0, and `config --format json | jq -r .name` equals the folder name
  - no bind source starts with `/docker/`, `/nextcloud`, `/blue2t/immich` or `/home/rxiao`
  - no top-level `volumes:` remain
  - the resolved `environment` equals the running container's, ignoring image defaults and the variables this task adds. Print differing variable **names** only
- [ ] **Step 2: run it.** Expected: FAIL, no stacks found.
- [ ] **Step 3: copy the 15 compose files.** Add `name:`, and swap each source path or named volume for its Task 4 target. In `.env`, single-quote every value so `$` and `#` survive.
- [ ] **Step 4: move inline passwords to `.env`** (mode 600) in duckdns, minio, nextcloud, nut and frigate, with names but no values in `.env.example`. Copy the existing `.env` files for ai-memory, immich, project-nomad, qbittorrent-nox, sonarr and `frigate/tracker`.
- [ ] **Step 5: copy hand-written config:** Nomad's `Caddyfile` (it holds a login's password hash: move that to `.env` as a Caddy `{$VAR}` first), `node_exporter/prometheus.yml`, `nut/prometheus_config/`, Frigate's `config/config.yml` to `frigate/config/`, and tracked `tracker/` files. `nut/conf` may hold passwords, so it is data and goes to `/apps/nut/conf`.
- [ ] **Step 6: Frigate config.** Mount `./config:/repo-config`, set `CONFIG_FILE=/repo-config/config.yml`, and replace the 6 inline camera logins with `{FRIGATE_...}` variables from `.env`. URL-encoded characters stay encoded.
- [ ] **Step 7: use the long bind form with `create_host_path: false`** for every `/c7/...`, `/blue2t/...` and `/torrents` source.
- [ ] **Step 8: write `nomad-extras/docker-compose.yml`** from `docker inspect nomad_kolibri_2 nomad_kiwix_server`: same names, images, commands, ports, mounts and restart policy, on external network `project-nomad_default`. Head comment: "Recovery only. Nomad normally manages these."
- [ ] **Step 9: run the test.** Expected: PASS for all 15.
- [ ] **Step 10: check for secrets before committing.** For every `.env` value of 6 or more characters, `git grep --cached -F` finds no match; print names only. Settings that aren't secret, such as usernames and paths, may be allowlisted by name.
- [ ] **Step 11: commit** `add all fifteen stacks`

### Task 4: Move the Docker apps

**Produces:** every stack running from `/apps/stacks/<stack>`.

`V` is `/var/lib/docker/volumes`. Move in this order:

| # | Stack | From | To |
|---|---|---|---|
| 1 | iperf3 | no data | |
| 2 | dokuwiki | `/docker/doku` | `/apps/dokuwiki` |
| 3 | duckdns | `V/duckdns_duckdns-config/_data` | `/apps/duckdns` |
| 4 | redis | `V/redis_redis_data/_data`, `V/redis_redis_insight_data/_data` | `/apps/redis/{data,insight}` |
| 5 | portrainer | `V/portrainer_portainer-data/_data` | `/apps/portrainer` |
| 6 | minio | `V/minio_minio-storage/_data` | `/apps/minio` |
| 7 | node_exporter | `V/node_exporter_{grafana,prometheus}-storage/_data` | `/apps/node_exporter/{grafana,prometheus}` |
| 8 | nut | `~/nut/conf`, `V/nut_{grafana,prometheus}-storage/_data` | `/apps/nut/{conf,grafana,prometheus}` |
| 9 | ai-memory | `~/ai-memory/data` | `/apps/ai-memory` |
| 10 | qbittorrent-nox | `/docker/qb0/config` | `/apps/qbittorrent-nox` |
| 11 | sonarr | `/docker/sonarr/config`, `~/sonarr/.radarr/config`, `V/sonarr_jackett-data/_data`, `/docker/plex`, `/docker/audiobookshelf/{db,metadata}`, `~/sonarr/.qb_{sonarr,radarr,readarr}_config` | `/apps/sonarr/{sonarr,radarr,jackett,plex,audiobookshelf/db,audiobookshelf/metadata,qb-sonarr,qb-radarr,qb-readarr}` |
| 12 | project-nomad | `~/project-nomad/{mysql,redis}`, `V/project-nomad_nomad-update-shared/_data`; in container `nomad_caddy`: `/data`, `/config` | `/apps/project-nomad/{mysql,redis,update-shared,caddy/data,caddy/config}` |
| 13 | frigate | `~/frigate/config` except `config.yml`; `~/frigate/tracker/state`; `V/frigate_frigate-storage/_data`, with its `clips/faces` and `exports` split out | `/apps/frigate/{config,tracker-state,faces,exports}`; the rest to `/c7/frigate` |
| 14 | immich | dataset `blue2t/immich`; `V/immich_model-cache/_data`; `immich_redis`'s unnamed volume | renamed; `/apps/immich/{model-cache,redis}` |
| 15 | nextcloud | dataset `zroot/nextcloud` | `/apps/nextcloud` |

**For each of 1 to 13:**

- [ ] **Step 1 [root]:** rsync while the app runs.
- [ ] **Step 2:** `docker compose stop` in the **old** folder. qBittorrent can take minutes; let it finish. Use `stop`, not `down`: Kolibri and Kiwix share Nomad's network.
- [ ] **Step 3 [root]:** rsync again with `--delete`, then a third time with `-n --itemize-changes`. Expected: no output. Check that the target path is the one in the table before using `--delete`.
- [ ] **Step 4:** `docker compose up -d` in `/apps/stacks/<stack>`.
- [ ] **Step 5: verify.** All containers are up after 60 s, with no old path or named volume in `docker inspect`, and the web page answers. No unnamed volume either, except `immich_server`'s empty `/data` (photos go to `/usr/src/app/upload`). Then run `docker diff` on each container: anything outside `/tmp`, `/run`, `/var/cache`, start-up edits to `/etc` and the app's own program files gets a mount before the stack counts as moved.
- [ ] **Step 6: the user opens the app and confirms** existing data is there.
- [ ] **Rollback:** `docker compose stop` in the new folder, `up -d` in the old. Anything written since the switch stays only in the new copy.

**Images (found 2026-12-24):** Nextcloud, its MariaDB, both Immich images, node_exporter's Grafana and Redis were running versions their local tags no longer point to, so `up` would have upgraded them mid-move. They are pinned by digest in the repo. Don't run `docker compose pull` in any old or new folder until that app has moved; `tests/test-config.sh` catches it.

**Folders must exist first:** all data binds use `create_host_path: false`, so create each target, including `/apps/project-nomad/caddy/{data,config}`, `/apps/immich/redis` and `/c7/frigate/{clips/faces,exports}`, before `up`. Also copy `~/project-nomad/ui-password.txt` to `/apps/project-nomad/`.

**Before any reboot after the first app has moved:** do Task 7 Step 1 (Docker waits for `/apps`), and point `restart-broken-containers-after-reboot` in `flake.nix` at `/apps/stacks/nut`. It restarts nut from `/home/rxiao/nut` at every boot, so it would bring back the old copy.

**Extra checks:** nut: `upsc` still reports the UPS and host shutdown still works. ai-memory: `/health` or the container health check passes, and a memory query works. frigate: all cameras live, a new recording lands in `/c7/frigate`, and saving in the config editor changes the repo file.

**14, immich:**

- [ ] **Step 1:** find other users of the old path: `grep -rn /blue2t/immich ~/machines-in-flakes`, and filebrowser's `indexed_paths`, `favorites` and `path_grants` tables. Tell the user about any.
- [ ] **Step 2:** stop Immich in the old folder.
- [ ] **Step 3 [root]:** `zfs rename blue2t/immich blue2t/apps/immich`, then `zfs inherit mountpoint blue2t/apps/immich`; confirm it is mounted at `/apps/immich`. Rsync the model cache.
- [ ] **Step 4:** set `UPLOAD_LOCATION=/apps/immich/library` and `DB_DATA_LOCATION=/apps/immich/postgres`; start; the photo count matches and one old and one new photo open.
- [ ] **Rollback [root]:** stop, rename back, `zfs set mountpoint=/blue2t/immich blue2t/immich`.

**15, nextcloud** (short downtime, because most data is sent while it runs):

- [ ] **Step 1 [root]:** `zfs send zroot/nextcloud@pre-apps | zfs receive -u blue2t/apps/nextcloud`
- [ ] **Step 2:** turn on maintenance mode with `occ`, then stop both containers.
- [ ] **Step 3 [root]:** snapshot `zroot/nextcloud@final`; `zfs send -i @pre-apps zroot/nextcloud@final | zfs receive -u -F blue2t/apps/nextcloud`; `zfs mount blue2t/apps/nextcloud`
- [ ] **Step 4:** start from the new folder, turn maintenance off, then check that `occ status` is healthy, files open and one device syncs.
- [ ] **Step 5: commit** any config fixes made along the way.

**Container audit, 2026-12-24** (`docker diff` on all 39 containers, plus their mounts and data paths): no user data is written inside a container. Three things had no named home and are now in the table: Immich's job queue, Caddy's state, and Frigate's faces and exports. The last two were in the recordings volume, which isn't backed up; mount them over `/media/frigate/clips/faces` and `/media/frigate/exports`. Portainer agent's certificate is recreated on start. `/c7` and `/blue2t/audiobooks` content survives a system-drive failure but isn't in the `/apps` backup.

### Task 5: Move Postgres and the native services

**File Browser (user decision, 2026-12-24):** it only refers to folders on the server, so migrate just its database and `/var/lib/filebrowser`. The folders it shows stay where they are and are out of scope, including `zroot/private`, `zroot/google-drive` and `zroot/dropbox`. Before each old path is retired, check `indexed_paths`, `favorites` and `path_grants` for paths this plan moves (`/nextcloud`, `/blue2t/immich`, `/docker`, and the moved folders in `/home/rxiao`) and tell the user which links need the new path.

- [ ] **Step 1:** save `pg_dumpall` to `/apps/postgres-pre-move.sql`, mode 600, and record row counts for every table in the 4 databases.
- [ ] **Step 2 [root]:** stop `fpv-manager filebrowser kanban stl-review postgresql` and the four `postgresqlBackup-*` timers.
- [ ] **Step 3 [root]:** for each of `/var/lib/postgresql`, `/var/backup/postgresql` and `/var/lib/{fpv-manager,filebrowser,kanban,stl-review}`: rename to `<path>.pre-apps`, create an empty folder with the same owner and mode, set the dataset's `mountpoint=<path> canmount=on`, mount it, and rsync from `.pre-apps`.
- [ ] **Step 4 [root]:** start everything. Row counts match; the 4 web pages answer on 10091, 10092, 10094 and 10095; an FPV video plays.
- [ ] **Step 5 [root]:** run `postgresqlBackup-fpv_manager`; the new dump is on `blue2t/apps/postgres-dumps`.
- [ ] **Rollback [root]:** stop, set those datasets to `canmount=noauto` and unmount them, remove the empty folders, rename `.pre-apps` back.

### Task 6: Recovery scripts in the repo

**Files:** `/apps/stacks/bin/{up-all,lock-images}`, `/apps/stacks/requires-mounts`, `/apps/stacks/tests/test-bin.sh`

**Interfaces, produces:**
- `lock-images`: writes `<stack>/images.lock.yml`, a compose override giving each running service `image: <repo>@sha256:...`.
- `up-all [--locked]`: starts every stack; exit 0 only if all started. `--locked` adds the lock file and `nomad-extras`.
- `requires-mounts`: lines of `<stack> <mountpoint>`: `qbittorrent-nox /torrents`, `frigate /c7/frigate`, `sonarr /c7/tv`, `sonarr /c7/movies`, `project-nomad /c7/nomad`.

- [ ] **Step 1: write `tests/test-bin.sh`** with fake `docker` and `mountpoint` commands on `PATH`. Assert:
  - a stack whose mount is missing is skipped and named, others still start, exit code is 1
  - one stack failing doesn't stop the rest, exit code is 1
  - `--locked` passes both `-f` files, and fails for a stack with no lock file
  - `nomad-extras` starts only with `--locked`, after `project-nomad`, and is skipped if its containers exist
  - `lock-images` with one stack stopped keeps that stack's old lock file
- [ ] **Step 2: run it.** Expected: FAIL, scripts missing.
- [ ] **Step 3: implement both** in bash. Digests come from the running container's image ID through `docker image inspect` `RepoDigests`, not from the tag, which may have moved.
- [ ] **Step 4: run it.** Expected: PASS. Then run the real `lock-images`: 15 lock files, each accepted by `docker compose config -q`.
- [ ] **Step 5: commit** `add up-all and lock-images`

### Task 7: Refuse to start without data

**Files:** `flake.nix`, athena module

- [ ] **Step 1: add `AssertPathIsMountPoint`** (in `unitConfig`) and `after = [ "zfs-mount.service" "zfs-import-blue2t.service" ]`: `docker` gets `/apps/stacks`; `postgresql` gets `/var/lib/postgresql`; each native service gets its own `/var/lib/<name>`.
- [ ] **Step 2: add `lock-images.service`** as rxiao with a daily timer.
- [ ] **Step 3: add `stacks-first-boot.service`**: oneshot after docker and network-online, `ConditionPathExists=/var/lib/athena-recover/pending`, runs `up-all --locked`. It removes the marker only on exit 0 or when the only skipped stack is `qbittorrent-nox`, and retries on failure every 5 minutes.
- [ ] **Step 4 [root]: rebuild and reboot.** Everything comes up; `systemctl --failed` is empty.
- [ ] **Step 5 [root]: test the guard.** Stop kanban, unmount `/var/lib/kanban`, start kanban. Expected: "Assertion failed", nothing written. Remount and start it.
- [ ] **Step 6: commit** `athena: don't start apps unless their data is mounted`

### Task 8: Snapshots, replication and the stale check

**Files:** `flake.nix`, athena module

- [ ] **Step 1 [root]:** create `exos12/backup` with `mountpoint=none canmount=off`. Check that `zroot` has at least 80 GB free. Frigate's old volume still uses 96 GB, so if it doesn't, bring forward that one deletion from Task 11, with the user's approval.
- [ ] **Step 2: sanoid.** Add:
  - `"blue2t/apps"`: production, `recursive = "zfs"`
  - `"zroot/root"`: 4 hourly, 2 daily, not recursive
  - `"zroot/torrents"`, `"zroot/private"`: 2 daily
  - `"c7/backup"`: `autosnap = false`, prune to 48 hourly, 30 daily, 6 monthly, recursive
  - `"exos12/backup"`: `autosnap = false`, prune to 7 daily, recursive
- [ ] **Step 3: syncoid**, all with `extraArgs = [ "--no-sync-snap" ]` and `recvOptions = "u"`:
  - at `*:15`: `blue2t/apps` to `c7/backup/apps` (recursive), `zroot/root` to `c7/backup/root`
  - at 03:00: `zroot/torrents` and `zroot/private` to `exos12/backup/<name>`
- [ ] **Step 4: `backup-check`** service and hourly timer: fails, and writes one line per problem to `/run/backup-check/status`, if the newest snapshot of `c7/backup/root`, or of any `blue2t/apps` child's copy, is over 3 hours old, or 36 hours for media. A missing copy counts as stale. athena's bash `initExtra` prints that file if it isn't empty.
- [ ] **Step 5 [root]: deploy**, run sanoid, then each syncoid unit (the first copies are long).
- [ ] **Step 6: verify atomic snapshots.** The newest `autosnap` name exists on every `blue2t/apps` child with a single `createtxg`. If not, the general `blue2t` rule is winning; fix that before going on.
- [ ] **Step 7: verify the copies.** Source and target `guid` match for the newest common snapshot of every dataset; nothing under `c7/backup` or `exos12/backup` is mounted; no `autosnap` was created on the target itself.
- [ ] **Step 8 [root]: verify the warning.** Stop the hourly syncoid timers, run `backup-check` with its limit lowered to 0 hours, log in, and see the warning. Restore both.
- [ ] **Step 9: commit** `athena: replicate apps, system and media`

### Task 9: `athena-recover` and the USB image

**Files:** create `athena-recover/athena-recover.sh`, `athena-recover/test.nix`, `docs/athena-recovery.md`; modify `flake.nix` (`nixosConfigurations.athena-recovery`, `checks.x86_64-linux.athena-recover`)

**Interfaces, produces:** `athena-recover <disk>`, and `athena-recover media` for use on the restored system.

- [ ] **Step 1: write the VM test** with small virtual disks and a fake `c7` holding `c7/backup/root`. Assert:
  - refuses, with the disk's checksum unchanged, for: a disk in any ZFS pool (imported or not), a mounted disk, a disk under 1.2 times the backup's size, a wrong serial, and no `c7/backup/root`
  - on a blank disk: the ESP has UUID `31E8-3EA2` and swap has `146198a5-e767-452d-8746-089d48abed38`; `zroot/root` has `mountpoint=legacy`; a known file matches; `/var/lib/docker` is empty; the pending marker exists; both pools are exported
  - a run interrupted after partitioning can be started again: a leftover `zroot` on the chosen disk is allowed only when the serial is typed a second time
- [ ] **Step 2: run it.** Expected: FAIL.
- [ ] **Step 3: implement.** Import `c7` with `-N -f -o readonly=on` (it was never exported by the dead system). Partitions: 1 GB ESP, 8 GB swap, the rest ZFS. Create `zroot` with `ashift=12`, `compression=zstd`, `mountpoint=none`. Install the bootloader with `NIXOS_INSTALL_BOOTLOADER=1` and `switch-to-configuration boot` inside `nixos-enter`. Before emptying `/var/lib/docker`, check that the path is on the new pool under `/mnt`.
- [ ] **Step 4: implement `media`:** send both datasets back from `exos12/backup`, set mountpoints `/torrents` and `/private`, then run `up-all --locked`. Refuse if the target dataset already exists.
- [ ] **Step 5: run it.** Expected: PASS.
- [ ] **Step 6: build the image** (NixOS minimal installer, ZFS, the script, SSH with your key) and write it to a USB stick. The user names the stick; confirm its model and size first.
- [ ] **Step 7: write `docs/athena-recovery.md`**, one page: new system drive; saved system broken (reinstall from the flake); `blue2t` lost (restore `c7/backup/apps`); restoring a single app from a snapshot.
- [ ] **Step 8: commit** `add athena-recover and its USB image`

### Task 10: Rehearse

The restored system must have **no network**: it carries athena's Tailscale identity and the tracker that moves a real camera.

- [ ] **Step 1 [root]:** create sparse 500 GB volumes on `exos12` for a VM's system disk, a stand-in `c7` and a stand-in `blue2t`. Boot the USB image in a VM on a host-only network.
- [ ] **Step 2 [root]:** inside the VM, create the stand-in pools. Send in the newest `root`, and `apps/{stacks,postgres,postgres-dumps,dokuwiki,kanban}`. Remove the network.
- [ ] **Step 3:** run `athena-recover` and time it.
- [ ] **Step 4: verify after reboot.** Login works; `/home` is there; Postgres starts and kanban shows its boards; with dokuwiki's image loaded from a file, `docker compose up -d` serves the wiki. Pools and services left out of the VM are expected to be down.
- [ ] **Step 5:** put the measured time and any surprises in `docs/athena-recovery.md`, fix what broke, and repeat until one clean run.
- [ ] **Step 6 [root]:** destroy the three volumes, checking each name first. Commit `docs: recovery rehearsal results`.

The VM doesn't test real firmware or downloading images. A spare SSD in athena would test the first.

### Task 11: Publish and clean up (each needs the user's yes)

- [ ] **Step 1:** create a private GitHub repo, repeat Task 3 Step 10 over the full history, and push. Push `machines-in-flakes` too.
- [ ] **Step 2:** change the passwords that were in the old git histories if those repos were ever shared.
- [ ] **Step 3:** after two weeks of normal use and a clean rehearsal, list each old location with its size and newest file: the migrated named volumes, `zroot/nextcloud`, `zroot/docker`, `*.pre-apps`, `c7/backup/pre`, old app folders in `/home`. Delete only what the user approves, by name.
- [ ] **Step 4:** list the older copies found along the way (`c7`, `blue2t` and `tm1t` `nextcloud`; `exos16/nextcloud-docker`; `exos12` and `exos16` `immich`; `c7`, `blue2t` and `tm1t` `docker`) for the user to decide.
