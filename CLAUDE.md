# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

This is a NixOS flake repository managing multiple machines. All NixOS configurations live in `flake.nix` as a single file. In addition, the repo contains the source of several local Go web services that run on `athena`, two standalone MCP servers for them, and supporting scripts.

## Common Commands

```bash
# Rebuild and switch the current machine
sudo nixos-rebuild switch --flake .#<hostname>

# Build without switching
sudo nixos-rebuild build --flake .#<hostname>

# Check flake evaluation
nix flake check

# Update flake inputs (all, or e.g. `nix flake update nixpkgs`)
nix flake update

# Format nix files
nixpkgs-fmt flake.nix

# Go services (each in its own directory):
cd filebrowser && go test ./...     # run tests (filebrowser, stl-review have tests)
cd filebrowser && golangci-lint run # lint (golangci-lint, gopls, go-mockery are system packages); filebrowser is not lint-clean yet (~50 errcheck findings)
```

## Architecture

`flake.nix` has two top-level parts:

1. **Flake packages** (`packages.x86_64-linux`) — local LLM servers and their wrappers (`inkling`, `qwen4`, `qwen4-12g`, `glimmer`, …; see below).
2. **`nixosConfigurations`** — four machines, each built from `makeSystemModule { hostName, extraModules }`.

Reusable modules are local `let` bindings:

- **`makeSystemModule`** — base module for all machines (GNOME/GDM, ZFS, Docker, Tailscale, systemd-boot, home-manager, user `rxiao`, common packages incl. Go toolchain, timezone `Australia/Melbourne`)
- **`makeStorageModule`** — ZFS boot/root/swap per machine (`rootPool`, `bootDevice`, `swapDevice`, `extraPools`); root is ZFS, `/boot` is vfat
- **`makeGoService`** — factory for local Go web services backed by PostgreSQL. One call-site per service; it builds the derivation, creates the system user/group, wires up the systemd unit, and declares the postgres database + user. Params: `pname`, `version`, `src`, `vendorHash`, `listenEnvVar`, `listenPort`, `dbDsnEnvVar`, `dbName`, `extraEnv`, optional `description` and `environmentFile`.
- **`makeServerModule`** — disables auto-suspend, enables SSH (optionally with password auth)
- **`makePython3Module`** — Python env (python314 on `nixpkgs-unstable`) with optional extra packages
- **`intelCpuModule` / `amdCpuModule`** — CPU-specific microcode and kernel modules
- **`nvidiaModule`** — NVIDIA drivers with container toolkit
- **`makeGpuClockLockModule`** — locks NVIDIA clocks to cut idle power (used on athena; Frigate's NVDEC pins the GPU at max boost)
- **`desktopAppsModule`** — GUI apps (Chrome, VSCode, Slack, etc.)
- **`googleSDKPackageModule`** — Google Cloud SDK with GKE auth and PubSub emulator
- **`printerModule`** — CUPS + Avahi for network printing (brother drivers)
- **`makeRouterMonitorModule`** — systemd service that powers off if the router (192.168.30.1) is unreachable (athena only)

### Go web services (athena)

The four services below are built with `buildGoModule` and run via `makeGoService` (pgx → PostgreSQL 16, trust auth, socket `/run/postgresql`):

| Service | Port | Notes |
|---------|------|-------|
| `fpv-manager` | 10091 | Drone inventory manager |
| `kanban` | 10092 | Shared board for the user and Claude: swimlanes (categories), assignee, type, Markdown + photos, repeating cards, Done/Cancelled cards archived after a week, session stamps; JSON API under `/api/v1` (see `kanban/DESIGN.md`) |
| `filebrowser` | 10094 | File browser written in this repo (Torrents tab, WebXR VR player, per-track playback speed); runs as user `rxiao` so it can read user files |
| `stl-review` | 10095 | 3D print viewer + annotation tool; runs as user `rxiao`; see `stl-review/README.md` for the API and data model |

`drive-monitor` (port 10090) is separate: a dependency-free Go web server for drive health, built inline in athena's module (`buildGoModule` with `vendorHash = null`) and run as its own systemd unit, with no database.

Notes:

- `filebrowser/.env` (gitignored, in the repo dir) holds admin credentials and qBittorrent creds; the systemd unit picks it up via `environmentFile`.
- `stl-review/static/` is embedded in the binary; `stl-review/jsbundle/build.sh` builds `static/vendor.js` (three.js bundle, committed so Nix builds need no network).
- `fpv-manager-mcp` is a standalone stdio MCP server (mcp-go) connecting to the fpv_manager postgres DB (default DSN `host=/run/postgresql dbname=fpv_manager user=fpv_manager sslmode=disable`); the flake builds it onto athena's PATH.
- `kanban-mcp` is a stdio MCP server that talks to the kanban JSON API (`KANBAN_URL`, default `http://athena:10092`), not the database; the flake builds it onto wotan's PATH. It stamps cards and comments with the Claude Code session (`CLAUDE_CODE_SESSION_ID`, its working directory, and the claude.ai link from `CLAUDE_CODE_BRIDGE_SESSION_ID`) unless a tool call overrides them, and has a `board_summary` tool. Build by hand with `CGO_ENABLED=0 go build` (a plain `go build` links against a loader NixOS doesn't have and fails with ENOENT; binaries are gitignored).
- kanban tests that need a database run only when `KANBAN_TEST_DSN` names a database called `kanban_test` (throwaway: `initdb -A trust`, `pg_ctl -o "-p 5499 -h 127.0.0.1"`, `createdb kanban_test`); without it they skip.
- When Go deps change, set `vendorHash = "";` in `flake.nix` and rebuild: the build fails with `got: sha256-…`, which is the new hash. Do not use `null` for modules with dependencies (it disables vendoring and the build fails without reporting a hash); `null` is only right for dependency-free modules like `drive-monitor`. (fpv-manager/stl-review share one vendorHash because their `go.sum` files are identical; re-check if their deps diverge. kanban has its own since it added goldmark.)
- The PostgreSQL server runs on athena only (dante just installs the `postgresql` package), with nightly dumps (`postgresqlBackup`) for `filebrowser`, `fpv_manager`, `kanban`, `stl_review`.
- Sanoid takes ZFS snapshots on athena's data pools (`blue2t`, `c7`, `exos12`, `exos16`, `tm1t`); `c7/tv` uses the daily-only "media" template.

### Inkling (local LLM, wotan)

`inkling` is Thinking Machines' Inkling-2-Mini (unsloth `Mainline_Support` UD-Q4_K_XL GGUF, 17.6 GB, sha256-verified, auto-downloads to `$HOME/models/inkling2`) on upstream llama.cpp b13004 (`cudaArch = 86`). It was the strongest local model in the 2026-12 tests when given 32k+ tokens to think.

- `nix run .#inkling` chats in the terminal; `inkling serve` runs web UI + OpenAI/Anthropic API on `localhost:8093`, default ctx 262144 (experts that don't fit spill to RAM, ~67 t/s)
- Runtime env: `INKLING_CTX`, `INKLING_DIR`, `INKLING_HOST`, `INKLING_VRAM_MARGIN`, `INKLING_LOG`; extra arguments go to llama.cpp
- `inkling serve` also writes its log to `$INKLING_LOG` (default `~/inkling.log`, overwritten on each start) via llama.cpp's `--log-file`
- Thinking effort comes from the chat template's `reasoning_effort` (default 0.9; `none`/`low`/`medium`/`high`); set with `--chat-template-kwargs '{"reasoning_effort":"medium"}'`
- Never override `inkling2_loop.loop.count`: at 2 or 4 loop passes the model produces garbage (it is trained for 3)
- `.#inkling-code` — `makeLocalCode` wrapper (see below) against `inkling serve`

### Qwen4 via seppia (local LLM, wotan and dante)

On wotan, `qwen4` is Qwen4-35B-A3B (unsloth UD-Q4_K_XL, 2 shards, 34 GB + DFlash2 drafter, sha256-verified, auto-download to `$HOME/models/qwen4`) on `seppia` (sfumato-ai, BUSL-1.1, pinned rev, `cudaArch = 86`, CUDA 12.8). `qwen4 bench` A/B (2026-12-13, seppia `72b9942`, DFlash2): current config (seal4 KV, 512K, vision) ~540 tok/s on code (HumanEval), ~360 on short prompts, ~260 on agent sessions; the previous bf16 KV / 262K / no-vision config was 10-16% faster (~620 / ~400 / ~310), but cannot fit 512K (llama.cpp: ~50).

- `qwen4 serve`: built-in chat UI, OpenAI API (`/v1/chat/completions`) and native Anthropic API (`/v1/messages`, `/v1/messages/count_tokens`) on `localhost:8003`, ctx 524288 (the model's native window is 1048576, no YaRN needed), `seal4` KV (4.4-bit SealKV, ~3 GB at 512K; bf16 would need ~16 GB), DFlash2 drafting, vision tower (`mmproj-BF16.gguf` sidecar, loaded as int8, ~0.6 GB; images work over `/v1/messages` incl. inside `tool_result`); uses ~24 GB VRAM and ~20 GB pinned host RAM. Prefill ~4K tok/s at 450-520K (a 512K prompt takes ~2 min). Revert to the faster config with `qwen4 serve --no-vision --quant kv=bf16` and `QWEN4_CTX=262144`. Any other argument goes to seppia (`qwen4 bench`, `qwen4 doctor <model>`)
- qwen4 runs on its own older build (`seppia-qwen4`, `72b9942`), not the 0.8.5 one glimmer uses (`seppia`). Tested 2026-12-26 on the 3090: 0.8.5 is faster in `bench` but refuses requests with "memory admission denied" (upstream #592) or leaves half the VRAM unused (`expert_fill_pressure`, #590). Before moving qwen4, check those two and test an image request followed by a long prompt, not just `bench`
- `qwen4/seppia-anthropic-usage.patch` (only for `seppia-qwen4`; fixed upstream since): `/v1/messages` counted cached tokens twice, so Claude Code's context meter read up to 2x and it compacted far too early
- qwen4 thinks briefly by design: the template's default effort is already `high` (`xhigh`/`low`/`off` via `chat_template_kwargs.reasoning_effort`). `/v1/messages` returns 400 for content blocks it doesn't know (e.g. `document`)
- Runtime env: `QWEN4_CTX`, `QWEN4_DIR`, `QWEN4_HOST`
- dante (3080 Ti 12 GB, 48 GB RAM) installs `.#qwen4-12g`, the same `qwen4` command and `.#qwen4-code`: UD-IQ4_XS, 256K, `seal2` KV, `--vram-budget auto` (~110 of 256 experts per layer on the GPU, ~17 GB pinned host RAM for the rest), DFlash2 and vision. Measured 2026-12-16: decode ~130-155 tok/s on short code/prose prompts, ~2 min to prefill 242K (~1850 tok/s). The 11 GB n-gram table is pinned in RAM when it fits (`PLE io=ram` in the log); when RAM is short seppia reads it from SSD instead (with 32 GB: ~85 tok/s, 6 min prefill)
- `.#qwen4-code` — `makeLocalCode` against seppia's `/v1/messages` on 8003, reading the context size from seppia's `/v1/models` (`max_model_len`). It sets `ssh = true` (`LOCAL_SANDBOX_SSH=1`): `~/.ssh/id_rsa`, `config` and `known_hosts` are mounted read-only so it can `git push` and `ssh athena`. That is the main key (full GitHub-account access), and a session on athena is not sandboxed. A wrapper runs `ssh -F ~/.ssh/config`, because in the sandbox's user namespace root-owned files look like they belong to nobody, and ssh then refuses `/etc/ssh/ssh_config.d`

### Muse-Glimmer via seppia (local LLM, wotan)

`glimmer` is Muse-Glimmer-1.5-30B (Meta, dense, Apache-2.0; unsloth UD-Q4_K_XL + Q8_0 vision tower + Meta's NVFP4 DFlash2 drafter, 19.6 GB, sha256-verified, auto-download to `$HOME/models/glimmer`) on `seppia` 0.8.5 plus later fixes. It does not fit on the GPU next to `qwen4`: run one at a time.

- `glimmer serve`: chat UI, OpenAI and Anthropic APIs on `localhost:8004`, ctx 262144. Measured 2026-12-26: decode ~75-95 tok/s (it thinks at length), prefill ~1350 tok/s at 20K and ~740 tok/s over a full 250K (5.5 min; follow-ups reuse the cache and take seconds), needle recalled at 167K of 250K, image at 250K fine with ~1 GB VRAM left
- `--vision dynamic` streams the vision tower in per image; resident it takes 2 GB and only ~111K context fits
- `--checkpoint-slots 4 --max-batch 1` matter: without checkpoints the sliding-window layers can't be rewound, so every edit to the history re-reads the whole prompt. `kv=int8` leaves room for only one checkpoint at 262K, hence `seal4`. The startup log shows the fitted number as `ckpt=`
- Runtime env: `GLIMMER_CTX`, `GLIMMER_DIR`, `GLIMMER_HOST`. `seppia plan` (via `glimmer plan ...`) dry-runs a memory plan without loading the model
- `.#glimmer-code` — `makeLocalCode` on 8004, without the SSH key

### Local Claude Code wrappers (`makeLocalCode`)

`.#inkling-code`, `.#qwen4-code` and `.#glimmer-code` are built by `makeLocalCode { name, port, ... }`. Each runs `claude` against its local model server (the matching `serve` must be running), with a separate `CLAUDE_CONFIG_DIR=$HOME/.claude-local`. The wrapper:

- reads the server's context size (llama.cpp's `/props` by default; `ctxUrl`/`ctxJq` override it) and passes it as `CLAUDE_CODE_MAX_CONTEXT_TOKENS` (Claude Code otherwise assumes 1M for an unknown model)
- sets the reply limit to 32768 on windows of 131072 or more, 8192 otherwise (`CLAUDE_CODE_MAX_OUTPUT_TOKENS` overrides)
- starts in `bypassPermissions` mode, inside `local-sandbox` (bubblewrap, `.#local-sandbox`): the system is read-only, only the current directory, `~/.claude-local` and the caches (`~/.cache`, `~/go`, `~/.npm`) are writable; the docker socket, `/run/user/$UID` (session D-Bus, ssh/gpg agents) and credentials (`~/.ssh`, `~/.claude`, `~/.claude.json`, `~/.config/ai-memory`, …) are hidden; no_new_privs blocks sudo. It refuses to run from `$HOME` or `/`
- disallows `Agent`, `Workflow`, `SendMessage`, `ListAgents`: on a one-slot llama-server, an agent pushes the main conversation out of the cache and the whole history is reprocessed

### Machines

| Hostname | Hardware | Notes |
|----------|----------|-------|
| `apollo` | Lenovo ThinkPad T490 (Intel) | Laptop with desktop apps, printer, Python env |
| `athena` | AMD Ryzen 7 3700X | Headless home server (no X/GNOME): Go web services + PostgreSQL + sanoid, NVIDIA (clock-locked), extra ZFS pools (blue2t, c7, exos12, exos16, tm1t), drive-monitor + smartd |
| `wotan` | Intel i5-13500 | Desktop with NVIDIA, Flatpak/Flathub, inkling, qwen4 and glimmer (seppia), opencode; shared dev box: `rxiao` may run `sudo nixos-rebuild` without a password (so Claude can switch after flake edits) |
| `dante` | AMD Ryzen 3950X | Desktop with NVIDIA (3080 Ti), qwen4, Steam, Temporal, PostgreSQL, extra pools (dante, tank) |

All `hostId` values are the placeholder `"00000000"`, and the running hosts use it. ZFS pools record the hostid, so leave it unless deliberately migrating a host's pools.

## nixpkgs Inputs

- `nixpkgs` → `nixos-26.05` (stable, default)
- `nixpkgs-unstable` → `nixos-unstable-small` (Python env, `ffmpeg-full`, `markitdown`, `bubblewrap`, inkling build, seppia, opencode)
- `nixpkgs-master` → `master` (helix, claude-code)
- `home-manager` → `release-26.05` (follows `nixpkgs`)
- `nixos-hardware` → `master` (e.g. ThinkPad T490 module)

Note: the `unstable` import carries an overlay that disables the `pandas-stubs` check phase on python314 (its test suite fails on Python 3.14 in nixos-unstable-small).

## Key Conventions

- `nixpkgs.config.allowUnfree = true` is set globally
- Docker uses ZFS storage driver; service waits for ZFS import (`wants`/`after = zfs-zed.service`)
- All machines use ZFS root with systemd-boot (EFI)
- Default editor: `helix` (`hx`)
- `networking.firewall.enable = false` on all machines
- `system.stateVersion = "25.05"`
- Nix builds run at idle CPU/IO priority on all machines
- Commit messages are prefixed by component: `flake:`, `filebrowser:`, `stl-review:`, etc.

## Other Files

- `stl-review/README.md` — full API/data-model docs for the stl-review service
- `filebrowser/verify/verify.mjs` — Playwright smoke-verification script for filebrowser (`FB_USER`/`FB_PASS`/`FB_BASE` env; `npm install` in `filebrowser/verify` first)
- `python_templates/` — dev-shell templates for ad-hoc Python envs (not used by the machines)
- `gdk/shell.nix` — shell with Google Cloud SDK + GKE auth plugin
- `helix/` — helix config (config.toml, languages.toml)
- `.sops.yaml` — sops/age creation rule for wotan secrets (`secrets/wotan/*.yaml`); groundwork only: there is no `secrets/` directory and no sops-nix input yet
