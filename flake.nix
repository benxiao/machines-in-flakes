{
  description = "all my machines in flakes";
  inputs.nixpkgs.url = "github:nixos/nixpkgs/nixos-26.05";
  inputs.nixpkgs-unstable.url = "github:nixos/nixpkgs/nixos-unstable-small";
  inputs.nixpkgs-master.url = "github:nixos/nixpkgs/master";

  inputs.nixos-hardware.url = "github:NixOS/nixos-hardware/master";
  inputs.ai-memory.url = "github:akitaonrails/ai-memory/v3.7.4";
  inputs.home-manager = {
    url = "github:nix-community/home-manager/release-26.05";
    inputs.nixpkgs.follows = "nixpkgs";
  };
  outputs = { self, nixpkgs, nixpkgs-unstable, nixpkgs-master, nixos-hardware, home-manager, ai-memory }:
    let
      # Inkling-2-Mini (Thinking Machines; 24 layers, the middle 12 run three
      # times per token) on wotan's RTX 3090. Upstream llama.cpp; unsloth's
      # "Mainline_Support" GGUF is the one stock llama.cpp loads. Best of the
      # local models in the 2026-12 tests, given room to think (32k+ tokens).
      #   nix run .#inkling            # chat in the terminal
      #   nix run .#inkling -- serve   # web UI + OpenAI/Anthropic API on localhost:8093
      # Runtime env: INKLING_CTX, INKLING_DIR, INKLING_HOST, INKLING_VRAM_MARGIN.
      # Do not change the loop count (inkling2_loop.loop.count): the model only
      # works with the 3 passes it was trained with.
      inkling =
        let
          pkgs = import nixpkgs-unstable {
            system = "x86_64-linux";
            config.allowUnfree = true;
          };
          llama-cpp = (pkgs.llama-cpp.override {
            cudaSupport = true;
            cudaPackages = pkgs.cudaPackages_12_8;
            nodejs_latest = pkgs.nodejs_24;
          }).overrideAttrs (old: rec {
            version = "13004";
            src = pkgs.fetchFromGitHub {
              owner = "ggml-org";
              repo = "llama.cpp";
              rev = "b${version}";
              hash = "sha256-v8pH2pkhxK5y8HaqtTERF+a0jkjFDG3WUM7t1XZJ9yo=";
            };
            npmDepsHash = "sha256-ogXf1Ay3TnCLbkMcXVHdZhxL3PzJdlMT+RyXpcy/Qrw=";
            cmakeFlags = old.cmakeFlags ++ [
              "-DCMAKE_CUDA_ARCHITECTURES=86"
              "-DGGML_CUDA_FA_ALL_QUANTS=ON"
              "-DLLAMA_BUILD_NUMBER=${version}"
            ];
            doCheck = false;
          });
        in
        pkgs.writeShellApplication {
          name = "inkling";
          runtimeInputs = [ pkgs.curl pkgs.coreutils ];
          text = ''
            dir="''${INKLING_DIR:-$HOME/models/inkling2}"
            file=Inkling-2-Mini-UD-Q4_K_XL.gguf
            model="$dir/$file"

            if [ ! -f "$model" ]; then
              mkdir -p "$dir"
              echo "Downloading $file (17.6 GB) to $dir" >&2
              curl -fL --retry 5 -C - -o "$model.part" \
                "https://huggingface.co/unsloth/Inkling-2-Mini-GGUF/resolve/main/Mainline_Support/$file""_file"
              echo "e64276656f072e9b2197a61723667cbdb71da66a716ffd966e572c21088f3cd3  $model.part" \
                | sha256sum -c -
              mv "$model.part" "$model"
            fi

            bin=llama-cli
            extra=()
            if [ "''${1:-}" = serve ]; then
              shift
              bin=llama-server
              # The server also logs to a file, so its log can be read from
              # outside the terminal it runs in; each start overwrites it.
              log="''${INKLING_LOG:-$HOME/inkling.log}"
              mkdir -p "$(dirname "$log")"
              echo "Logging to $log" >&2
              extra=(--host "''${INKLING_HOST:-127.0.0.1}" --port 8093 -np 1
                --alias inkling
                --log-file "$log")
            fi

            # The experts that don't fit in VRAM run from system RAM; at 262144
            # tokens it still generates ~67 t/s.
            exec "${llama-cpp}/bin/$bin" -m "$model" \
              -c "''${INKLING_CTX:-262144}" -fa on -ctk q8_0 -ctv q8_0 \
              --fit-target "''${INKLING_VRAM_MARGIN:-512}" \
              --temp 1.0 --top-p 1.0 --top-k 0 --min-p 0 \
              "''${extra[@]}" "$@"
          '';
        };

      # Qwen4-35B-A3B (hybrid MoE, 3B active) on wotan's RTX 3090 via seppia
      # (sfumato-ai), a CUDA engine built for this model: it caches 236 of 256
      # experts per layer in VRAM, keeps the 11 GB n-gram table in pinned host
      # RAM and drafts with DFlash2. ~310 tok/s on code, ~225 on prose, vs
      # ~50 for llama.cpp on the same card and quant (2026-12-07).
      # Licence BUSL-1.1: free for personal use.
      #   nix run .#qwen4 -- serve   # web UI + OpenAI and Anthropic APIs on :8003
      #   nix run .#qwen4 -- bench   # any other argument goes to seppia itself
      # Claude Code (`qwen4-code`) uses seppia's native /v1/messages.
      # Runtime env: QWEN4_CTX, QWEN4_DIR, QWEN4_HOST. Uses ~20 GB pinned RAM.
      makeSeppia = { version, rev, hash, patches ? [ ] }:
        let
          pkgs = import nixpkgs-unstable {
            system = "x86_64-linux";
            config.allowUnfree = true;
          };
          cudaPackages = pkgs.cudaPackages_12_8;
        in
        cudaPackages.backendStdenv.mkDerivation {
          pname = "seppia";
          inherit version patches;
          src = pkgs.fetchFromGitHub {
            owner = "sfumato-ai";
            repo = "seppia";
            inherit rev hash;
          };
          nativeBuildInputs = [ pkgs.cmake pkgs.ninja cudaPackages.cuda_nvcc pkgs.autoAddDriverRunpath ];
          buildInputs = with cudaPackages; [ cuda_cudart cccl libcublas ];
          cmakeFlags = [
            "-DCMAKE_BUILD_TYPE=Release"
            "-DCMAKE_CUDA_ARCHITECTURES=86"
            "-DSEPPIA_BUILD_TESTS=OFF"
          ];
          postInstall = ''
            mkdir -p $out/share/doc/seppia
            mv $out/LICENSE $out/THIRD_PARTY_NOTICES.txt $out/share/doc/seppia/
          '';
        };

      seppia = makeSeppia {
        version = "0.8.5-unstable-2026-12-25";
        rev = "c786b2025c55f8fba419db3818e2a3422f2c8328";
        hash = "sha256-3KTbA8kuCEJdGdXuJUdnWoR7fxnloKTDMq8E8a3dLas=";
      };

      # qwen4 stays on this older build: on the 3090, 0.8.5 refuses requests
      # ("memory admission denied", upstream #592) or leaves half the VRAM unused
      # ("expert_fill_pressure", #590; ~77 tok/s). Retry when both are fixed; the
      # patches then go, and `--vision PATH` becomes `--mmproj PATH`.
      seppia-qwen4 = makeSeppia {
        version = "0.6.4-unstable-2026-12-12";
        rev = "72b99423909474a7a2a9bd6aa99e0c915cb575f7";
        hash = "sha256-wX1ysSjdSOpwwgi2T6SponTDHeZYo5aMGecGV6Gm0Tg=";
        # /v1/messages reports input_tokens as the whole prompt and the cached
        # part again as cache_read_input_tokens (OpenAI semantics); Anthropic's
        # input_tokens excludes cached tokens, and Claude Code adds the two, so
        # its context meter would read up to 2x and compact far too early.
        # kv-grow left only 256 MiB of VRAM free, so at long context an
        # image request (the vision encoder allocates its scratch per image)
        # or the desktop's own use of the GPU hit cudaErrorMemoryAllocation.
        patches = [ ./qwen4/seppia-anthropic-usage.patch ./qwen4/seppia-kv-grow-headroom.patch ];
      };

      # Shell function for the seppia wrappers: resumable, sha256-verified download.
      fetchModelFile = ''
        fetch() { # path url sha256
          [ -f "$1" ] && return
          echo "Downloading $2 to $1" >&2
          curl -fL --retry 5 -C - -o "$1.part" "$2"
          echo "$3  $1.part" | sha256sum -c -
          mv "$1.part" "$1"
        }
      '';

      # `quant`/`sha1` pick the unsloth GGUF (shard 2, the n-gram table, is the
      # same file in every quant of this family; `sha2` is its hash). `ctx` is
      # the default context; `serveFlags` are the per-GPU seppia flags.
      makeQwen4 = { quant, sha1, sha2, ctx, serveFlags }:
        let
          pkgs = nixpkgs-unstable.legacyPackages.x86_64-linux;
        in
        pkgs.writeShellApplication {
          name = "qwen4";
          runtimeInputs = [ pkgs.curl pkgs.coreutils ];
          text = ''
            dir="''${QWEN4_DIR:-$HOME/models/qwen4}"
            mkdir -p "$dir/DFlash2"
            ${fetchModelFile}
            hf=https://huggingface.co/unsloth/Qwen4-35B-A3B-GGUF/resolve/main/${quant}
            model="$dir/Qwen4-35B-A3B-${quant}-00001-of-00002.gguf"
            fetch "$model" "$hf/Qwen4-35B-A3B-${quant}-00001-of-00002.gguf" \
              ${sha1}
            fetch "$dir/Qwen4-35B-A3B-${quant}-00002-of-00002.gguf" "$hf/Qwen4-35B-A3B-${quant}-00002-of-00002.gguf" \
              ${sha2}
            df=https://huggingface.co/RadixArk/Qwen4-35B-A3B-Dflash2/resolve/main
            fetch "$dir/DFlash2/model.safetensors" "$df/model.safetensors" \
              50dd263ecee4e8e8ec26c1a7c3d3b9630450305483c35cad2f4b60cb7ad3dc9d
            [ -f "$dir/DFlash2/config.json" ] || curl -fL -o "$dir/DFlash2/config.json" "$df/config.json"
            # Vision tower (ViT sidecar); seppia loads it as int8, ~0.6 GB VRAM.
            fetch "$dir/mmproj-BF16.gguf" https://huggingface.co/unsloth/Qwen4-35B-A3B-GGUF/resolve/main/mmproj-BF16.gguf \
              db3ccef727493272bd338ca87a3e186caaf5fe442118de1c561f7e07ac15a70e

            if [ "''${1:-}" != serve ]; then
              exec ${seppia-qwen4}/bin/seppia "$@"
            fi
            shift

            exec ${seppia-qwen4}/bin/seppia serve "$model" \
              --drafter dflash2 --drafter-path "$dir/DFlash2" \
              --vision "$dir/mmproj-BF16.gguf" \
              --embed-host ${nixpkgs.lib.escapeShellArgs serveFlags} \
              --ctx "''${QWEN4_CTX:-${toString ctx}}" \
              --host "''${QWEN4_HOST:-127.0.0.1}" --port 8003 --model-id qwen4 "$@"
          '';
        };

      qwen4Shard2Sha = "419b93856e79a6f2338160d98d3b6b75042c57786af92c3010405b7b808dc4b4";

      # wotan (24 GB). 524288 ctx (the model's native window is 1048576): bf16
      # KV would need 16 GB there, so use seal4 (4.4 bits, ~3 GB at 512K; best
      # fidelity of seppia's SealKV formats, recalled a needle at 453K).
      qwen4 = makeQwen4 {
        quant = "UD-Q4_K_XL";
        sha1 = "c70ce391c1a6bb464837e52c5c5648292cb48b7ab38fb01b2238ed0676b97cb8";
        sha2 = qwen4Shard2Sha;
        ctx = 524288;
        serveFlags = [ "--quant" "kv=seal4" ];
      };

      # dante (3080 Ti, 12 GB, 48 GB RAM): the smaller IQ4_XS quant, and the
      # experts that don't fit in VRAM stay in pinned host RAM.
      qwen4-12g = makeQwen4 {
        quant = "UD-IQ4_XS";
        sha1 = "9ac1d6d207656af457571f7acd06896f0af1a71c40cd14ea1c99d2c1d2bd1832";
        sha2 = qwen4Shard2Sha;
        ctx = 262144;
        serveFlags = [ "--quant" "kv=seal2" "--vram-budget" "auto" ];
      };

      # Muse-Glimmer-1.5-30B (Meta, dense, Apache-2.0) on wotan's RTX 3090 via
      # seppia, with Meta's DFlash2 drafter and the vision tower. It fills the
      # GPU, so stop `qwen4 serve` first.
      # The vision tower is streamed in per image (`--vision dynamic`): resident,
      # it takes 2 GB and the context would have to drop to ~111K.
      # Without checkpoints its sliding-window layers can't be rewound, so any
      # edit to the history (Claude Code drops old thinking) re-reads the whole
      # prompt at ~1300 tok/s. kv=int8 leaves room for only one checkpoint, and
      # without `--max-batch 1` the space goes to parallel slots instead.
      #   nix run .#glimmer -- serve   # web UI + OpenAI and Anthropic APIs on :8004
      # Runtime env: GLIMMER_CTX, GLIMMER_DIR, GLIMMER_HOST.
      glimmer =
        let
          pkgs = nixpkgs-unstable.legacyPackages.x86_64-linux;
        in
        pkgs.writeShellApplication {
          name = "glimmer";
          runtimeInputs = [ pkgs.curl pkgs.coreutils ];
          text = ''
            dir="''${GLIMMER_DIR:-$HOME/models/glimmer}"
            mkdir -p "$dir/DFlash2"
            ${fetchModelFile}
            hf=https://huggingface.co/unsloth/Muse-Glimmer-1.5-30B-GGUF/resolve/main
            model="$dir/Muse-Glimmer-1.5-30B-UD-Q4_K_XL.gguf"
            fetch "$model" "$hf/Muse-Glimmer-1.5-30B-UD-Q4_K_XL.gguf" \
              638bff03d01a73b9a6efb869f8044e629f42664e947d1fc41956cdc192d584fa
            # Vision tower; seppia runs Q8_0 natively.
            fetch "$dir/mmproj-Q8_0.gguf" "$hf/mmproj-Muse-Glimmer-1.5-30B-Q8_0.gguf" \
              c4710bf65bd1434e801932207a8912944b0b00153c748949fd76b266f7e5eb48
            df=https://huggingface.co/meta-models/Muse-Glimmer-1.5-30B-NVFP4-assistant/resolve/main
            fetch "$dir/DFlash2/model.safetensors" "$df/model.safetensors" \
              afc273ea55477d3a64e32082ad3b06f4b55004146d4f7e96e4f990eef0a07cfe
            for f in config.json hf_quant_config.json model.safetensors.index.json; do
              [ -f "$dir/DFlash2/$f" ] || curl -fL -o "$dir/DFlash2/$f" "$df/$f"
            done

            if [ "''${1:-}" != serve ]; then
              exec ${seppia}/bin/seppia "$@"
            fi
            shift

            exec ${seppia}/bin/seppia serve "$model" \
              --drafter dflash2 --drafter-path "$dir/DFlash2" \
              --mmproj "$dir/mmproj-Q8_0.gguf" --vision dynamic \
              --vram-reserve 1gb \
              --embed-host --quant kv=seal4 \
              --max-batch 1 --checkpoint-slots 4 \
              --ctx "''${GLIMMER_CTX:-262144}" \
              --host "''${GLIMMER_HOST:-127.0.0.1}" --port 8004 --model-id glimmer "$@"
          '';
        };

      # `local-sandbox CMD...`: run CMD in a bubblewrap sandbox for agents driven
      # by local models (they run with bypassPermissions, as rxiao). Inside:
      # the whole system is visible read-only, so every installed tool runs; the
      # current directory (the project), the agent's own config dir and the
      # package caches are writable. Hidden: the docker socket (root via
      # `docker run -v /:/host`), /run/user/$UID (the session D-Bus could start
      # programs outside the sandbox; also the ssh/gpg agents) and credentials.
      # bwrap sets no_new_privs, so sudo cannot elevate even with a NOPASSWD rule.
      # LOCAL_SANDBOX_SSH=1 opts in to SSH (git push to GitHub, ssh athena): the
      # key ~/.ssh/id_rsa, config and known_hosts are mounted read-only. That key
      # is the main one, with full GitHub-account access, and a session on
      # another host is outside the sandbox.
      local-sandbox =
        let
          pkgs = nixpkgs-unstable.legacyPackages.x86_64-linux;
          # In the sandbox's user namespace root-owned files appear owned by
          # nobody, and ssh refuses the system ssh_config.d files; read only
          # the user's config.
          sandboxSsh = pkgs.writeShellScriptBin "ssh" ''
            exec ${pkgs.openssh}/bin/ssh -F "$HOME/.ssh/config" "$@"
          '';
        in
        pkgs.writeShellApplication {
          name = "local-sandbox";
          runtimeInputs = [ pkgs.bubblewrap ];
          text = ''
            if [ "$#" -eq 0 ]; then
              echo "usage: local-sandbox COMMAND [ARGS...]" >&2
              exit 2
            fi
            project=$(pwd -P)
            home=$(cd "$HOME" && pwd -P)
            # The project becomes writable: refuse / and $HOME or its parents.
            case "$home/" in
              "$project"/*)
                echo "local-sandbox: run it from a project directory, not $project" >&2
                exit 1 ;;
            esac
            args=(
              --ro-bind / /
              --dev /dev
              --proc /proc
              --tmpfs /tmp
              --tmpfs "/run/user/$(id -u)"
              --unshare-pid --unshare-ipc
              --die-with-parent
            )
            [ -e /run/docker.sock ] && args+=(--ro-bind /dev/null /run/docker.sock)
            # Credentials: directories become empty, files read as empty.
            for p in .ssh .gnupg .docker .claude .config/ai-memory \
                     .local/share/ai-memory .config/gh .config/gcloud .aws .kube; do
              [ -d "$HOME/$p" ] && args+=(--tmpfs "$HOME/$p")
            done
            if [ "''${LOCAL_SANDBOX_SSH:-}" = 1 ]; then
              for p in id_rsa id_rsa.pub config known_hosts; do
                [ -f "$HOME/.ssh/$p" ] && args+=(--ro-bind "$HOME/.ssh/$p" "$HOME/.ssh/$p")
              done
              export PATH="${sandboxSsh}/bin:$PATH" GIT_SSH_COMMAND="${sandboxSsh}/bin/ssh"
            fi
            for p in .claude.json .netrc .git-credentials; do
              [ -f "$HOME/$p" ] && args+=(--ro-bind /dev/null "$HOME/$p")
            done
            # Writable: caches (go, pip, npm, nix eval), the agent's config, the project.
            mkdir -p "$HOME/.cache" "$HOME/go" "$HOME/.npm" "$HOME/.claude-local"
            for p in .cache go .npm .claude-local; do
              args+=(--bind "$HOME/$p" "$HOME/$p")
            done
            args+=(--bind "$project" "$project" --chdir "$project")
            exec env -u SSH_AUTH_SOCK -u DBUS_SESSION_BUS_ADDRESS TMPDIR=/tmp \
              LOCAL_SANDBOX=1 bwrap "''${args[@]}" -- "$@"
          '';
        };

      # Claude Code against a local model server; start `<name> serve` first.
      # Separate config dir: the normal login, plugins and MCP servers stay
      # out of it (they would not fit in the context anyway).
      # Starts in bypassPermissions mode: the model runs commands and edits
      # files without asking. A later `--permission-mode manual` overrides it.
      # The context size is read from the model server (`ctxPort`, default
      # `port`) at `ctxUrl`, field `ctxJq`.
      # `ssh = true` gives the sandbox the SSH key (see local-sandbox).
      makeLocalCode = { name, port, ctxPort ? port, ctxUrl ? "/props", ctxJq ? ".default_generation_settings.n_ctx", ssh ? false }:
        let
          pkgs = nixpkgs-unstable.legacyPackages.x86_64-linux;
        in
        pkgs.writeShellApplication {
          name = "${name}-code";
          runtimeInputs = [ pkgs.curl pkgs.jq local-sandbox ];
          text = ''
            url=http://127.0.0.1:${toString port}
            if ! curl -sf -m 5 "$url/health" >/dev/null; then
              echo "No model server at $url. Run '${name} serve' in another terminal." >&2
              exit 1
            fi
            # Claude Code assumes 1M tokens for a model it doesn't know and then
            # never compacts in time, so pass it the running server's size.
            ctxurl=http://127.0.0.1:${toString ctxPort}${ctxUrl}
            ctx=$(curl -sf -m 5 "$ctxurl" | jq -er '${ctxJq}') || {
              echo "Could not read the context size from $ctxurl" >&2
              exit 1
            }
            export CLAUDE_CODE_MAX_CONTEXT_TOKENS="''${CLAUDE_CODE_MAX_CONTEXT_TOKENS:-$ctx}"
            unset ANTHROPIC_API_KEY
            export CLAUDE_CONFIG_DIR="$HOME/.claude-local"
            export ANTHROPIC_BASE_URL="$url"
            export ANTHROPIC_AUTH_TOKEN=local
            export ANTHROPIC_MODEL=${name}
            export ANTHROPIC_DEFAULT_HAIKU_MODEL=${name}
            # Hitting the limit throws the reply away and stops the task, so
            # keep it generous (a runaway reply still ends after ~8-12 min);
            # a small window such as athena's 32768 keeps 8192.
            out=8192
            if [ "$ctx" -ge 131072 ]; then out=32768; fi
            export CLAUDE_CODE_MAX_OUTPUT_TOKENS="''${CLAUDE_CODE_MAX_OUTPUT_TOKENS:-$out}"
            export CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1
            # Tool search answers with tool_reference content parts, which
            # local chat templates reject (Inkling's raises "Unsupported content
            # part type"), so declare every tool up front instead.
            export ENABLE_TOOL_SEARCH=false
            # claude itself comes from the system PATH
            # No subagents or workflows: llama-server has one slot, so an agent
            # pushes the main conversation out of it and the whole history
            # has to be processed again.
            # Sandboxed (see local-sandbox): it writes only to this directory.
            ${if ssh then "export LOCAL_SANDBOX_SSH=1" else "unset LOCAL_SANDBOX_SSH"}
            exec local-sandbox claude --permission-mode bypassPermissions \
              --disallowedTools "Agent,Workflow,SendMessage,ListAgents" "$@"
          '';
        };

      inkling-code = makeLocalCode { name = "inkling"; port = 8093; };
      # seppia's native Anthropic API on :8003; it reports the context size
      # as max_model_len.
      qwen4-code = makeLocalCode {
        name = "qwen4";
        port = 8003;
        ctxUrl = "/v1/models";
        ctxJq = ".data[0].max_model_len";
        ssh = true;
      };

      # No `ssh = true`: only qwen4-code was given the SSH key.
      glimmer-code = makeLocalCode {
        name = "glimmer";
        port = 8004;
        ctxUrl = "/v1/models";
        ctxJq = ".data[0].max_model_len";
      };

      # LocModel (NEXORA SOFTWARE): closed-source Tauri desktop app that installs
      # llama.cpp backends and runs GGUF / image / video models. Upstream ships
      # only .deb and AppImage, so it runs in appimageTools' FHS env, where the
      # prebuilt backends and Python wheels it downloads at runtime can find a
      # normal /usr/lib. No checksum is published; the hash is from our download.
      locmodel =
        let
          pkgs = nixpkgs.legacyPackages.x86_64-linux;
          pname = "locmodel";
          version = "3.8.0";
          src = pkgs.fetchurl {
            url = "https://dl.locmodel.com/LocModel_${version}_amd64.AppImage";
            hash = "sha256-BNrG3oqSB60WtSx2IabWeeUNT9pRlPJyc/pY37wLQXw=";
          };
          contents = pkgs.appimageTools.extractType2 { inherit pname version src; };
          # The app launcher puts the bundle's usr/lib on LD_LIBRARY_PATH, and the
          # llama-server backends it downloads inherit that. The bundle ships only
          # libcrypto (OpenSSL 3.0.13, from Ubuntu 24.04), no libssl, so a backend
          # paired the bundle's libcrypto with the FHS env's newer libssl and died
          # with "version `OPENSSL_3.x.0' not found". Dropping the bundled copy
          # makes everything use the FHS env's matching libssl + libcrypto.
          fixedContents = pkgs.runCommand "${pname}-${version}-no-bundled-libcrypto" { } ''
            cp -r ${contents} $out
            chmod -R u+w $out
            rm $out/usr/lib/libcrypto.so.3
          '';
        in
        pkgs.appimageTools.wrapAppImage {
          inherit pname version;
          src = fixedContents;
          extraPkgs = p: [ p.python3 p.git ];
          extraInstallCommands = ''
            install -Dm444 ${contents}/LocModel.desktop $out/share/applications/locmodel.desktop
            substituteInPlace $out/share/applications/locmodel.desktop --replace-fail 'Exec=LocModel' 'Exec=locmodel'
            cp -r ${contents}/usr/share/icons $out/share/icons
          '';
        };
      # Comfy Desktop (Comfy-Org): Electron app that installs and runs ComfyUI,
      # by default under ~/ComfyUI-Installs. Run as an AppImage for the same
      # reason as LocModel: the Python environments it downloads need a normal
      # /usr/lib. Version and build id come from
      # https://download.todesktop.com/241130tqe9q3y/latest-linux.yml.
      comfy-desktop =
        let
          pkgs = nixpkgs.legacyPackages.x86_64-linux;
          pname = "comfy-desktop";
          version = "1.2.5";
          build = "2612089j3jd34zh";
          src = pkgs.fetchurl {
            url = "https://download.todesktop.com/241130tqe9q3y/comfyui-desktop-2-${version}-build-${build}-x86_64.AppImage";
            hash = "sha256-Zqc4zz7kH/DIrjlgAoOGO9Abb9/X/5/QChw6PlKKZVQ=";
          };
          contents = pkgs.appimageTools.extractType2 { inherit pname version src; };
        in
        pkgs.appimageTools.wrapAppImage {
          inherit pname version;
          src = contents;
          extraPkgs = p: [ p.git ];
          # --no-sandbox: what upstream's desktop entry and README pass.
          extraInstallCommands = ''
            source ${pkgs.makeWrapper}/nix-support/setup-hook
            wrapProgram $out/bin/comfy-desktop --add-flags --no-sandbox
            install -Dm444 ${contents}/comfyui-desktop-2.desktop $out/share/applications/comfy-desktop.desktop
            substituteInPlace $out/share/applications/comfy-desktop.desktop --replace-fail 'Exec=AppRun --no-sandbox' 'Exec=comfy-desktop'
            cp -r ${contents}/usr/share/icons $out/share/icons
          '';
        };
      # Bambu Studio: nixpkgs' package is unfree, so it is never cached and
      # compiles from source. This is Bambu's own AppImage (the Ubuntu 24.04
      # build), with webkit2gtk and GStreamer from the FHS env.
      bambu-studio =
        let
          pkgs = nixpkgs.legacyPackages.x86_64-linux;
          pname = "bambu-studio";
          version = "02.09.02.65";
          src = pkgs.fetchurl {
            url = "https://github.com/bambulab/BambuStudio/releases/download/v${version}/BambuStudio_ubuntu24.04-v${version}-20261208142859.AppImage";
            hash = "sha256-epT+1ehRFX3W7BiHenZX3W1kByhMWSc20xRFVe1bwEw=";
          };
          contents = pkgs.appimageTools.extractType2 { inherit pname version src; };
        in
        pkgs.appimageTools.wrapAppImage {
          inherit pname version;
          src = contents;
          extraPkgs = p: [ p.webkitgtk_4_1 p.glib-networking ]
            ++ (with p.gst_all_1; [ gstreamer gst-plugins-base gst-plugins-good gst-plugins-bad gst-libav ]);
          # WebKitGTK's DMA-BUF renderer draws blank web views on NVIDIA.
          profile = ''
            export WEBKIT_DISABLE_DMABUF_RENDERER=1
            # NVIDIA's GLX fails with BadAlloc when the 3D view is created (crash,
            # or a blank view), so draw with Mesa's OpenGL on Vulkan (Zink).
            export __GLX_VENDOR_LIBRARY_NAME=mesa
            export __EGL_VENDOR_LIBRARY_FILENAMES=/run/opengl-driver/share/glvnd/egl_vendor.d/50_mesa.json
            export MESA_LOADER_DRIVER_OVERRIDE=zink
            export GALLIUM_DRIVER=zink
            # Without this it asks at start whether to use the system CA bundle.
            export SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
            # "English" switches to en_GB, which the host's locale archive lacks.
            # NixOS sets the _2_27 name, which takes precedence over LOCALE_ARCHIVE.
            export LOCALE_ARCHIVE_2_27=${pkgs.glibcLocales}/lib/locale/locale-archive
            export GIO_EXTRA_MODULES=/usr/lib/gio/modules
          '';
          extraInstallCommands = ''
            install -Dm444 ${contents}/BambuStudio.desktop $out/share/applications/BambuStudio.desktop
            substituteInPlace $out/share/applications/BambuStudio.desktop --replace-fail 'Exec=AppRun' 'Exec=bambu-studio'
            install -Dm444 ${contents}/BambuStudio.png $out/share/icons/hicolor/256x256/apps/BambuStudio.png
          '';
        };
    in
    {
      packages.x86_64-linux.local-sandbox = local-sandbox;
      packages.x86_64-linux.inkling = inkling;
      packages.x86_64-linux.inkling-code = inkling-code;
      packages.x86_64-linux.seppia = seppia;
      packages.x86_64-linux.qwen4 = qwen4;
      packages.x86_64-linux.qwen4-12g = qwen4-12g;
      packages.x86_64-linux.qwen4-code = qwen4-code;
      packages.x86_64-linux.glimmer = glimmer;
      packages.x86_64-linux.glimmer-code = glimmer-code;
      packages.x86_64-linux.locmodel = locmodel;
      packages.x86_64-linux.comfy-desktop = comfy-desktop;
      packages.x86_64-linux.bambu-studio = bambu-studio;
      checks.x86_64-linux.athena-backup = import ./athena-backup/test.nix { pkgs = nixpkgs.legacyPackages.x86_64-linux; };

      nixosConfigurations =
        let
          system = "x86_64-linux";
          unstable = import nixpkgs-unstable {
            inherit system;
            config = {
              allowUnfree = true;
            };
            overlays = [
              (final: prev: {
                # python3/python3Packages are aliases for python314/python314Packages,
                # so the override must land on python314 itself to be visible everywhere.
                python314 = prev.python314.override {
                  packageOverrides = pyFinal: pyPrev: {
                    # pandas-stubs' own test suite fails on Python 3.14 (nixos-unstable-small);
                    # it's only a nativeCheckInput for pdfplumber's checkPhase, not used at runtime.
                    pandas-stubs = pyPrev.pandas-stubs.overridePythonAttrs (_: {
                      doCheck = false;
                      pythonImportsCheck = [ ];
                    });
                  };
                };
              })
            ];
          };

          master = import nixpkgs-master {
            inherit system;
            config.allowUnfree = true;
          };

          intelCpuModule = ({ ... }: {
            powerManagement.cpuFreqGovernor = "powersave";
            hardware.cpu.intel.updateMicrocode = true;
          });

          amdCpuModule = ({ ... }: {
            boot.kernelModules = [ "kvm-amd" ];
            hardware.cpu.amd.updateMicrocode = true;
          });

          desktopAppsModule = ({ pkgs, ... }: {
            programs.gnome-terminal.enable = true;
            environment.systemPackages = with pkgs; [
              chromium
              unstable.google-chrome
              audacity
              betterlockscreen
              postman
              # openshot-qt
              ledger-live-desktop
              vscode
              gimp
              nextcloud-client
              mongodb-compass
              slack
              mendeley
              gnome-boxes
              gnome-text-editor
              baobab
              file-roller
              gnome-system-monitor
              nautilus
              gnome-logs
              gnome-power-manager
              # alacritty
              gnome-chess
              stockfish
              celluloid
              vlc
              firefox
              tor-browser
              libreoffice
              nomacs
              joplin-desktop
            ];
          });

          googleSDKPackageModule = ({ pkgs, ... }:
            let
              gdk = pkgs.google-cloud-sdk.withExtraComponents
                (with pkgs.google-cloud-sdk.components; [
                  gke-gcloud-auth-plugin
                  pubsub-emulator
                ]);
            in
            {
              environment.systemPackages = [
                gdk
              ];
            });

          makePython3Module =
            { additionalPkgFun ? p: [ ]
            }: ({ pkgs, ... }:
            let
              defaultPkgFun = p: with p; [
                python-lsp-server
                ipython
                pandas
                jupyter
                markitdown
              ] ++ additionalPkgFun (p);

              python3env = unstable.python3.withPackages (defaultPkgFun);

              # Python 3.14.11's Doc/conf.py names search_scorer.js relative to Doc/, but
              # nixpkgs runs sphinx from the source root, so the docs fail to build.
              # Drop this once nixpkgs' python314.doc builds again.
              python3doc = unstable.python3.doc.overrideAttrs (_: {
                postPatch = ''
                  substituteInPlace Doc/conf.py --replace-warn \
                    '"tools/static/search_scorer.js"' "\"$PWD/Doc/tools/static/search_scorer.js\""
                '';
              });
            in
            {
              environment.systemPackages = [
                (python3env // { doc = python3doc; })
              ];
            });

          printerModule = ({ pkgs, ... }: {
            services.printing.enable = true;
            services.avahi.enable = true;
            services.avahi.nssmdns4 = true;
            services.printing.drivers = [ pkgs.brlaser pkgs.brgenml1lpr pkgs.brgenml1cupswrapper ];
            # for a WiFi printer
            services.avahi.openFirewall = false;
          });

          makeServerModule = { allowPassWordAuthentication ? false }: ({ ... }: {
            services.displayManager.gdm.autoSuspend = false;
            security.polkit.extraConfig = ''
              polkit.addRule(function(action, subject) {
                if (action.id == "org.freedesktop.login1.suspend" ||
                  action.id == "org.freedesktop.login1.suspend-multiple-sessions" ||
                  action.id == "org.freedesktop.login1.hibernate" ||
                  action.id == "org.freedesktop.login1.hibernate-multiple-sessions")
                {
                  return polkit.Result.NO;
                }
              });
            '';
            services.openssh = {
              enable = true;
              settings.PasswordAuthentication = allowPassWordAuthentication;
            };
          });

          nvidiaModule = ({ ... }: {
            services.xserver.videoDrivers = [ "nvidia" ];
            hardware.nvidia.nvidiaPersistenced = true;
            hardware.nvidia.open = false;
            hardware.nvidia.modesetting.enable = true;
            hardware.graphics.enable32Bit = true;
            # docker  run  --device=nvidia.com/gpu=0 --rm nvidia/cuda:11.0.3-base-ubuntu20.04 nvidia-smi
            hardware.nvidia-container-toolkit.enable = true;
          });

          # Frigate's continuous NVDEC decode keeps a CUDA context open at all
          # times, which pins the GPU near max boost clock (and ~100-160W)
          # even though actual utilization is <30%. Locking the clock range
          # low is enough for NVDEC (fixed-function hardware) without hurting
          # decode throughput.
          makeGpuClockLockModule = { minClockMHz, maxClockMHz }: ({ config, ... }: {
            systemd.services.nvidia-clock-lock = {
              description = "Lock NVIDIA GPU clocks to reduce idle power draw";
              wants = [ "nvidia-persistenced.service" ];
              after = [ "nvidia-persistenced.service" ];
              wantedBy = [ "multi-user.target" ];
              serviceConfig = {
                Type = "oneshot";
                RemainAfterExit = true;
                ExecStart = "${config.hardware.nvidia.package.bin}/bin/nvidia-smi -lgc ${toString minClockMHz},${toString maxClockMHz}";
                ExecStop = "${config.hardware.nvidia.package.bin}/bin/nvidia-smi -rgc";
              };
            };
          });

          # Caps NVIDIA board power (the limit resets on every boot): quieter
          # fans and less heat, at a small cost in peak throughput.
          makeGpuPowerLimitModule = { watts }: ({ config, pkgs, ... }:
            let smi = "${config.hardware.nvidia.package.bin}/bin/nvidia-smi"; in {
              systemd.services.nvidia-power-limit = {
                description = "Cap NVIDIA GPU power at ${toString watts} W";
                wants = [ "nvidia-persistenced.service" ];
                after = [ "nvidia-persistenced.service" ];
                wantedBy = [ "multi-user.target" ];
                serviceConfig = {
                  Type = "oneshot";
                  RemainAfterExit = true;
                  ExecStart = "${smi} -pl ${toString watts}";
                  ExecStop = pkgs.writeShellScript "nvidia-power-limit-reset" ''
                    ${smi} -pl "$(${smi} --query-gpu=power.default_limit --format=csv,noheader,nounits)"
                  '';
                };
              };
            });

          makeRouterMonitorModule = { routerIp ? "192.168.30.1" }: ({ pkgs, ... }: {
            systemd.services.router-monitor = {
              description = "Router Monitor Service";
              wants = [ "network-online.target" ];
              after = [ "network-online.target" ];
              wantedBy = [ "multi-user.target" ];
              serviceConfig = {
                ExecStart = pkgs.writeShellScript "router-monitor" ''
                  ROUTER_IP='${routerIp}';
                  MAX_ATTEMPTS=5;
                  SLEEP_INTERVAL=30s;
                  attempt=0;
                  while true; do
                    if ${pkgs.iputils}/bin/ping -c 1 $ROUTER_IP > /dev/null; then
                      attempt=0;
                      echo 'Router is reachable. No action required.';
                    else
                      echo "Router is unreachable. Attempt $attempt of $MAX_ATTEMPTS.";
                      attempt=$((attempt + 1));
                      if [ $attempt -ge $MAX_ATTEMPTS ]; then
                        echo "Router has been unreachable for $MAX_ATTEMPTS attempts. Initiating shutdown.";
                        poweroff
                      fi;
                    fi;
                    sleep $SLEEP_INTERVAL;
                  done
                '';
                Restart = "on-failure";
                Type = "simple";
              };
            };
          });

          makeStorageModule =
            { rootPool ? "zroot/root"
            , bootDevice ? "/dev/nvme0n1p3"
            , swapDevice ? "/dev/nvme0n1p2"
            , extraPools ? [ ]

            }: ({ pkgs, lib, modulesPath, ... }: {
              boot.initrd.availableKernelModules = [ "nvme" ];
              fileSystems."/" = { device = rootPool; fsType = "zfs"; };
              fileSystems."/boot" = { device = bootDevice; fsType = "vfat"; };
              swapDevices = [{ device = swapDevice; }];
              boot.zfs.extraPools = extraPools;

              # Both of these used to be `true`. forceImportRoot is still the
              # default while stateVersion < 26.11, but nixpkgs now warns about
              # it: `-f` on the root pool import skips ZFS's guards, so a pool
              # that another running host still owns gets mounted read-only and
              # a genuinely broken root boots anyway (then fails in confusing
              # ways once multi-user.target is reached). forceImportAll is worse
              # — it force-imports *every* pool the initrd can see, including
              # foreign/backup/USB pools, and pins their labels to this hostId.
              # Pools we actually want are named in extraPools above, so nothing
              # here relies on the force.
              # After an unclean shutdown that really needs it, boot once with
              # `zfs_force=1` added to the kernel command line in systemd-boot.
              boot.zfs.forceImportRoot = false;
              boot.zfs.forceImportAll = false;

              # Silent bit-rot: on these mirrors a bad read is repaired from the
              # other copy and nothing is ever logged unless the data was
              # unreadable, so a degrading disk shows up as a pool-wide
              # checksum error months later. Scrubbing finds it while the
              # damaged copy is still small enough to be rebuilt. Default
              # calendar is monthly with a 6h randomised delay.
              services.zfs.autoScrub.enable = true;
            });

          # Factory for local Go web services backed by PostgreSQL.
          # Builds the derivation, creates the system user/group, wires up the
          # systemd unit, and declares the postgres database + user — all in one
          # module so adding a new service is a single call-site change.
          makeGoService =
            { pname
            , version
            , src
            , vendorHash
            , description ? pname
            , listenEnvVar
            , listenPort
            , dbDsnEnvVar
            , dbName
            , extraEnv ? { }
            , environmentFile ? null
            }: ({ pkgs, lib, ... }:
            let
              svcUser = builtins.replaceStrings [ "-" ] [ "_" ] pname;
              pkg = pkgs.buildGoModule { inherit pname version src vendorHash; ldflags = [ "-X main.appVersion=${version}" ]; };
            in
            {
              services.postgresql.ensureDatabases = [ dbName ];
              services.postgresql.ensureUsers = [{
                name = svcUser;
                ensureDBOwnership = true;
              }];
              users.users.${svcUser} = {
                isSystemUser = true;
                group = svcUser;
                description = "${pname} service user";
              };
              users.groups.${svcUser} = { };
              systemd.services.${pname} = {
                inherit description;
                wantedBy = [ "multi-user.target" ];
                # postgresql.target includes postgresql-setup.service, which creates the
                # ensureUsers role; ordering after postgresql.service alone races it on first start
                after = [ "network.target" "postgresql.target" ];
                requires = [ "postgresql.target" ];
                # its data is a dataset on blue2t; don't start on an empty folder without it
                unitConfig.AssertPathIsMountPoint = "/var/lib/${pname}";
                environment = {
                  ${listenEnvVar} = listenPort;
                  ${dbDsnEnvVar} = "host=/run/postgresql dbname=${dbName} user=${svcUser} sslmode=disable";
                } // extraEnv;
                serviceConfig = {
                  ExecStart = "${pkg}/bin/${pname}";
                  Restart = "on-failure";
                  RestartSec = "5s";
                  User = svcUser;
                  Group = svcUser;
                  StateDirectory = pname;
                } // lib.optionalAttrs (environmentFile != null) {
                  EnvironmentFile = environmentFile;
                };
              };
            });

          makeSystemModule =
            { hostName
            , extraModules ? [ ]
            }: {
              inherit system;
              modules =
                [
                  home-manager.nixosModules.home-manager
                  ({ pkgs, lib, config, modulesPath, ... }:
                    {
                      imports = [ (modulesPath + "/installer/scan/not-detected.nix") ];
                      nix.extraOptions = "experimental-features = nix-command flakes";
                      # Run Nix builds at idle CPU/IO priority so big source builds
                      # (e.g. unfree packages with no binary cache, like bambu-studio)
                      # don't make the desktop sluggish.
                      nix.daemonCPUSchedPolicy = "idle";
                      nix.daemonIOSchedClass = "idle";
                      nixpkgs.config.allowUnfree = true;

                      hardware.bluetooth.enable = true;
                      hardware.ledger.enable = true;

                      boot.loader.systemd-boot.enable = true;
                      boot.loader.systemd-boot.configurationLimit = 15;

                      boot.extraModprobeConfig = ''
                        options zfs zfs_arc_max=8884901888
                      '';
                      boot.loader.efi.canTouchEfiVariables = true;

                      # hostId is set per-machine below; run `head -c 8 /etc/machine-id` on each host
                      networking.hostName = hostName;
                      time.timeZone = "Australia/Melbourne";

                      # services.logind.extraConfig = ''
                      #   RuntimeDirectorySize=10G
                      # '';

                      i18n.defaultLocale = "en_AU.UTF-8";
                      services.gnome.core-apps.enable = false;
                      services.gnome.localsearch.enable = false;
                      services.gnome.tinysparql.enable = false;
                      services.gnome.gnome-remote-desktop.enable = false;
                      services.xserver.enable = true;
                      services.desktopManager.gnome.enable = true;
                      services.displayManager.gdm.enable = true;
                      services.libinput.enable = true;
                      services.pcscd.enable = true;
                      services.tailscale.enable = true;
                      services.zfs.trim.enable = true;
                      # enable gpg
                      programs.gnupg.agent = {
                        enable = true;
                        pinentryPackage = pkgs.pinentry-curses;
                        enableSSHSupport = true;
                      };

                      programs.gnome-disks.enable = true;
                      programs.tmux = {
                        enable = true;
                        historyLimit = 50000;
                        extraConfig = ''
                          set -g mouse on
                          # every new session starts as three equal-width side-by-side panes
                          set-hook -g session-created 'split-window -h -c "#{pane_current_path}"; split-window -h -c "#{pane_current_path}"; select-layout even-horizontal; select-pane -t :.0'
                        '';
                      };
                      environment.systemPackages = with pkgs; [
                        bartib
                        btop
                        nix-index
                        nix-init
                        nix-tree
                        nixpkgs-review
                        nil
                        nixpkgs-fmt
                        unstable.ffmpeg-full
                        docker-compose
                        openssl
                        git
                        git-lfs
                        pinentry-curses
                        bottom
                        master.claude-code
                        iotop
                        broot
                        bandwhich
                        zellij
                        tokei
                        choose
                        fd
                        rnr
                        tealdeer
                        # inspection tools Claude reaches for (JSON, SQLite DBs, file types)
                        jq
                        sqlite
                        file
                        usbutils
                        lm_sensors
                        smartmontools
                        nmap
                        unzip
                        unrar
                        pv
                        ouch
                        silver-searcher
                        master.helix
                        wget
                        tig
                        xclip
                        tree
                        atop
                        go
                        gcc
                        golangci-lint
                        gopls
                        go-mockery
                        sysstat
                      ];
                      users.users.rxiao = {
                        isNormalUser = true;
                        extraGroups = [ "wheel" "docker" "dialout" ];
                      };
                      virtualisation.libvirtd.enable = true;
                      # nixos-26.05's libvirtd module adds a virtchd unit with
                      # cloud-hypervisor on its path, and cloud-hypervisor 53.1 is
                      # marked insecure (GHSA-v7p5-939x-236r). VMs here run on QEMU,
                      # so drop the Cloud Hypervisor driver daemon.
                      systemd.services.virtchd.enable = false;
                      systemd.services.virtchd.path = lib.mkForce [ ];
                      virtualisation.docker = {
                        enable = true;
                        storageDriver = "zfs";
                        liveRestore = false;
                        daemon.settings = {
                          dns = [ "8.8.8.8" "1.1.1.1" ];
                        };
                      };
                      systemd.services.docker.wants = [ "zfs-zed.service" ];
                      systemd.services.docker.after = [ "zfs-zed.service" ];
                      hardware.graphics.enable = true;
                      networking.firewall.enable = false;
                      system.stateVersion = "25.05";

                      home-manager.useGlobalPkgs = true;
                      home-manager.useUserPackages = true;
                      home-manager.users.rxiao = { pkgs, ... }: {
                        programs.bash = {
                          enable = true;
                          initExtra = ''
                            ${pkgs.fastfetch}/bin/fastfetch -l small
                          '';
                          sessionVariables = {
                            RUST_BACKTRACE = "1";
                            EDITOR = "hx";
                          };
                          shellAliases = {
                            nix-generations = "nix profile history --profile /nix/var/nix/profiles/system";
                            athena = "ssh rxiao@athena.pinto-stargazer.ts.net";
                          };
                        };
                        home.stateVersion = "25.05";
                      };
                    })

                ] ++ extraModules;
            };
        in
        {
          # Lenovo T490
          apollo = nixpkgs.lib.nixosSystem (makeSystemModule {
            hostName = "apollo";
            extraModules = [
              (makeStorageModule { })
              ({ pkgs, lib, modulesPath, ... }:
                {
                  networking.hostId = "00000000"; # replace: run `head -c 8 /etc/machine-id` on apollo
                  environment.systemPackages = with pkgs; [
                    asunder
                  ];
                })
              intelCpuModule
              printerModule
              (makePython3Module {
                additionalPkgFun = p: [
                  # p.langchain-community
                  # p.langchain
                  # p.langchain-chroma
                ];
              })
              desktopAppsModule
              googleSDKPackageModule
              nixos-hardware.nixosModules.lenovo-thinkpad-t490
            ];

          });
          # amd ryzen 7 3700x
          athena = nixpkgs.lib.nixosSystem (makeSystemModule {
            hostName = "athena";
            extraModules = [
              ({ pkgs, lib, config, modulesPath, ... }:
                let
                  drive-monitor = pkgs.buildGoModule {
                    pname = "drive-monitor";
                    version = "0.1.0";
                    src = ./drive-monitor;
                    vendorHash = null;
                  };
                in
                {
                  networking.hostId = "00000000"; # replace: run `head -c 8 /etc/machine-id` on athena

                  # Periodic SMART health checks on all drives (logs to the
                  # journal — journalctl -u smartd — no notification method
                  # configured yet: no X server here to pop an x11 alert, and
                  # mail needs an MTA this machine doesn't have set up).
                  services.smartd.enable = true;

                  # Automated snapshots on the data pools, so recovering from
                  # a fat-fingered delete or a buggy reorg script doesn't
                  # depend on remembering to `zfs snapshot` beforehand. Named
                  # autosnap_* — distinct from, and never touches, manually
                  # taken snapshots like blue2t@2026-08-29. Deliberately
                  # modest retention as a trial; safe to enable=false or
                  # retune later. zroot is left out for now (mixes the OS,
                  # which is reproducible from this flake, with the
                  # /torrents dataset — a separate decision).
                  services.sanoid = {
                    enable = true;
                    templates.production = {
                      hourly = 24;
                      daily = 7;
                      weekly = 4;
                      monthly = 3;
                      yearly = 0;
                      autosnap = true;
                      autoprune = true;
                    };
                    # For datasets Tdarr re-encodes in place: every transcode
                    # leaves the original pinned by any snapshot older than
                    # it, so production's 3-month tail filled c7 (Oct 2026,
                    # 3.1T of x264 originals held under c7/tv). Dailies only
                    # caps that at about a week of transcodes.
                    templates.media = {
                      hourly = 0;
                      daily = 7;
                      weekly = 0;
                      monthly = 0;
                      yearly = 0;
                      autosnap = true;
                      autoprune = true;
                    };
                    # Frigate deletes old recordings itself; snapshots would
                    # keep them on disk for months.
                    templates.unmanaged = {
                      autosnap = false;
                      autoprune = false;
                    };
                    datasets = {
                      "blue2t".useTemplate = [ "production" ];
                      "blue2t".recursive = true;
                      "c7".useTemplate = [ "production" ];
                      "c7".recursive = true;
                      # Overrides the recursive c7 entry; sanoid applies
                      # sections in file order and [c7] sorts first.
                      "c7/frigate".useTemplate = [ "unmanaged" ];
                      "c7/tv".useTemplate = [ "media" ];
                      "exos12".useTemplate = [ "production" ];
                      "exos12".recursive = true;
                      "exos16".useTemplate = [ "production" ];
                      "exos16".recursive = true;
                      "tm1t".useTemplate = [ "production" ];
                      "tm1t".recursive = true;
                    };
                  };

                  # Headless server — no GPU or monitor attached
                  services.xserver.enable = lib.mkForce false;
                  services.displayManager.gdm.enable = lib.mkForce false;
                  services.desktopManager.gnome.enable = lib.mkForce false;

                  services.postgresql = {
                    enable = true;
                    package = pkgs.postgresql_16;
                    authentication = pkgs.lib.mkOverride 10 ''
                      local  all  all              trust
                      host   all  all  127.0.0.1/32  trust
                      host   all  all  ::1/128       trust
                    '';
                  };

                  # Nightly dumps for the app databases; kept as plain
                  # pg_dump SQL (current + previous) next to the ZFS snapshots,
                  # so a dump can be restored into another Postgres version.
                  services.postgresqlBackup = {
                    enable = true;
                    databases = [ "filebrowser" "fpv_manager" "kanban" "stl_review" ];
                    compression = "zstd";
                  };

                  # Both are datasets on blue2t. Without them Postgres would create
                  # a new empty database, and the dumps would land on the system drive.
                  systemd.services.postgresql.unitConfig.AssertPathIsMountPoint = "/var/lib/postgresql";
                  systemd.services.postgresqlBackup-filebrowser.unitConfig.AssertPathIsMountPoint = "/var/backup/postgresql";
                  systemd.services.postgresqlBackup-fpv_manager.unitConfig.AssertPathIsMountPoint = "/var/backup/postgresql";
                  systemd.services.postgresqlBackup-kanban.unitConfig.AssertPathIsMountPoint = "/var/backup/postgresql";
                  systemd.services.postgresqlBackup-stl_review.unitConfig.AssertPathIsMountPoint = "/var/backup/postgresql";

                  systemd.services.restart-broken-containers-after-reboot = {
                    wantedBy = [ "multi-user.target" ];
                    after = [
                      "zfs-mount.service"
                      "docker.service"
                      "zfs-import-blue2t.service"
                      "zfs-import-c7.service"
                      "zfs-import-exos12.service"
                      "zfs-import-exos16.service"
                    ];
                    requires = [
                      "docker.service"
                      "zfs-import-blue2t.service"
                      "zfs-import-c7.service"
                      "zfs-import-exos12.service"
                      "zfs-import-exos16.service"
                    ];
                    serviceConfig.Type = "oneshot";
                    script = ''
                      for app in nut
                      do
                        if ! cd /apps/stacks/$app 2>/dev/null; then
                          echo "$app: directory not found, skipping"
                          continue
                        fi
                        echo "$app: restarting..."
                        ${pkgs.docker-compose}/bin/docker-compose down || true
                        if ! ${pkgs.docker-compose}/bin/docker-compose up -d; then
                          echo "$app: failed to start (check docker-compose config)"
                        fi
                      done
                    '';
                  };
                  systemd.services.drive-monitor = {
                    description = "Drive Health Monitor";
                    wantedBy = [ "multi-user.target" ];
                    after = [ "network.target" ];
                    path = [ pkgs.smartmontools pkgs.zfs ];
                    serviceConfig = {
                      ExecStart = "${drive-monitor}/bin/drive-monitor";
                      Restart = "on-failure";
                      RestartSec = "5s";
                    };
                  };
                })
              (makeGoService {
                pname = "fpv-manager";
                version = "0.20.0";
                src = ./fpv-manager;
                vendorHash = "sha256-Qs23BHgrlK0P5BREEzS5Y/2G7mL1pcSd1k3z8NUw/mM=";
                description = "FPV Drone Inventory Manager";
                listenEnvVar = "FPV_LISTEN";
                listenPort = ":10091";
                dbDsnEnvVar = "FPV_DB_DSN";
                dbName = "fpv_manager";
                extraEnv = {
                  FPV_VIDEO_DIR = "/var/lib/fpv-manager/videos";
                  FPV_TELEMETRY_DIR = "/var/lib/fpv-manager/telemetry";
                  FPV_FFMPEG = "${unstable.ffmpeg-full}/bin/ffmpeg";
                };
              })
              # MCP server for Claude Code (stdio); on PATH as fpv-manager-mcp
              ({ pkgs, ... }: {
                environment.systemPackages = [
                  (pkgs.buildGoModule {
                    pname = "fpv-manager-mcp";
                    version = "1.0.0";
                    src = ./fpv-manager-mcp;
                    vendorHash = "sha256-U3vMO5ZssiExX2olrvlO5uHTS6Z1pHeJVUSLgRm9ZyE=";
                  })
                ];
              })
              (makeGoService {
                pname = "kanban";
                version = "0.6.0";
                src = ./kanban;
                # own hash since goldmark (Markdown) was added; if deps change, set vendorHash = "" and copy the "got:" hash
                vendorHash = "sha256-nTDLCTfXqDltYFM2lp2S2h0HQg4hU5wh9eYRGogUwLY=";
                description = "Kanban Board";
                listenEnvVar = "KANBAN_LISTEN";
                listenPort = ":10092";
                dbDsnEnvVar = "KANBAN_DB_DSN";
                dbName = "kanban";
                extraEnv = {
                  KANBAN_UPLOAD_DIR = "/var/lib/kanban/uploads";
                };
              })
              (makeGoService {
                pname = "filebrowser";
                version = "1.47.0";
                src = ./filebrowser;
                vendorHash = "sha256-R3f71rgvNDjl++YkFdmm4sXlu2LW9QvUvmVysQQRFJc=";
                description = "File Browser";
                listenEnvVar = "FB_LISTEN";
                listenPort = ":10094";
                dbDsnEnvVar = "FB_DB_DSN";
                dbName = "filebrowser";
                extraEnv = {
                  FB_FFMPEG = "${unstable.ffmpeg-full}/bin/ffmpeg";
                  FB_MARKITDOWN = "${unstable.python3Packages.markitdown}/bin/markitdown";
                  # Torrents page: qBittorrent search plugins run under this
                  # python inside a bubblewrap sandbox (network only, no files).
                  FB_PYTHON = "${unstable.python3}/bin/python3";
                  FB_BWRAP = "${unstable.bubblewrap}/bin/bwrap";
                  # default for audio shorter than this (seconds) restarting from the top
                  # instead of resuming; 0 = resume every track. Each user can override
                  # it under Settings → Playback.
                  FB_AUDIO_RESUME_MIN_SEC = "900";
                };
                # Create filebrowser/.env (gitignored) with:
                #   FB_ADMIN_USERNAME=admin
                #   FB_ADMIN_PASSWORD=your-password
                #   FB_QBT_URL=http://127.0.0.1:20080   (qbittorrent-nox, for Torrents → Send)
                #   FB_QBT_USER=...
                #   FB_QBT_PASS=...
                environmentFile = "/home/rxiao/machines-in-flakes/filebrowser/.env";
              })
              ({ lib, ... }: {
                # run as rxiao so it can read user-owned files and directories
                systemd.services.filebrowser.serviceConfig.User = lib.mkForce "rxiao";
              })
              (makeGoService {
                pname = "stl-review";
                version = "0.8.0";
                src = ./stl-review;
                # same pgx deps as kanban/fpv-manager
                vendorHash = "sha256-Qs23BHgrlK0P5BREEzS5Y/2G7mL1pcSd1k3z8NUw/mM=";
                description = "STL Review (3D print viewer + annotations)";
                listenEnvVar = "STLR_LISTEN";
                listenPort = ":10095";
                dbDsnEnvVar = "STLR_DB_DSN";
                dbName = "stl_review";
                extraEnv = {
                  # every ~/<project>/stl/ directory is a project
                  STLR_HOME = "/home/rxiao";
                  STLR_SHOT_DIR = "/var/lib/stl-review/shots";
                  # parametric parts: runs ~/<project>/cad/<part>.py (build123d venv, see ~/cad/README.md)
                  STLR_CAD_RUN = "/home/rxiao/cad/bin/cadrun";
                };
              })
              ({ lib, ... }: {
                # home is 0700; also lets Claude read the screenshots without sudo
                systemd.services.stl-review.serviceConfig.User = lib.mkForce "rxiao";
              })
              # What isn't on another pool yet: the apps' data, and the system drive with /home.
              (import ./athena-backup/module.nix {
                dest = "exos12/backup";
                trees."blue2t/apps" = "apps";
                # Below zroot/root there are only Docker's image layers.
                only."zroot/root" = "root";
              })
              (makeRouterMonitorModule { })
              nvidiaModule
              (makeGpuClockLockModule { minClockMHz = 300; maxClockMHz = 900; })
              # ai-memory CLI for Claude Code hooks (the server runs in docker, ~/ai-memory)
              { environment.systemPackages = [ ai-memory.packages.x86_64-linux.default ]; }
              (makeStorageModule {
                # by ID: blue2t has an NVMe too, so nvme0/nvme1 can swap over
                swapDevice = "/dev/disk/by-uuid/146198a5-e767-452d-8746-089d48abed38";
                bootDevice = "/dev/disk/by-uuid/31E8-3EA2";
                extraPools = [ "blue2t" "c7" "exos12" "exos16" "tm1t" ];
              })
              (makeServerModule { })
              amdCpuModule
              (makePython3Module { })
              googleSDKPackageModule
            ];
          });
          # intel 13500
          wotan = nixpkgs.lib.nixosSystem (makeSystemModule {
            hostName = "wotan";
            extraModules = [
              intelCpuModule
              printerModule
              googleSDKPackageModule
              desktopAppsModule
              (makePython3Module { })
              (makeServerModule { })
              nvidiaModule
              # quieter fans, less heat; the 3090's default is 350 W
              (makeGpuPowerLimitModule { watts = 280; })
              (makeStorageModule {
                swapDevice = "/dev/nvme2n1p2";
                bootDevice = "/dev/disk/by-uuid/DED6-AF46";
                extraPools = [ "wotan" ];
              })
              ({ pkgs, ... }: {
                networking.hostId = "00000000"; # replace: run `head -c 8 /etc/machine-id` on wotan
                programs.steam = {
                  enable = true;
                  remotePlay.openFirewall = true;
                };
                # Flatpak for apps nixpkgs serves poorly.
                services.flatpak.enable = true;
                systemd.services.flatpak-repo = {
                  description = "Add the Flathub remote";
                  wantedBy = [ "multi-user.target" ];
                  wants = [ "network-online.target" ];
                  after = [ "network-online.target" ];
                  path = [ pkgs.flatpak ];
                  serviceConfig.Type = "oneshot";
                  script = ''
                    flatpak remote-add --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo
                  '';
                };
                home-manager.users.rxiao = { lib, ... }: {
                  programs.bash.shellAliases = {
                    mendeley = "mendeley-reference-manager --no-sandbox";
                  };
                  # Bambu Studio is unresponsive for more than GNOME's default
                  # 5 s on every start, which brought up "not responding".
                  dconf.settings."org/gnome/mutter".check-alive-timeout = lib.hm.gvariant.mkUint32 20000;
                };
              })
              { environment.systemPackages = [ inkling inkling-code qwen4 qwen4-code glimmer glimmer-code locmodel comfy-desktop bambu-studio unstable.opencode ]; }
              # MCP server for Claude Code (stdio) on the shared kanban on athena (KANBAN_URL, default http://athena:10092)
              ({ pkgs, ... }: {
                environment.systemPackages = [
                  (pkgs.buildGoModule {
                    pname = "kanban-mcp";
                    version = "2.0.1";
                    src = ./kanban-mcp;
                    vendorHash = "sha256-5gILaNa01+rgGAk/WUnpiXY5scqzzleUr7fkYKYkjZE=";
                    env.CGO_ENABLED = 0;
                  })
                ];
              })
              # wotan is a shared dev box (the user and Claude): let rxiao run
              # nixos-rebuild without a password so Claude can switch after
              # flake edits. Effectively root for rxiao, who is already
              # root-equivalent via the docker group. Other sudo commands
              # still ask for the password. athena deliberately not included.
              {
                security.sudo.extraRules = [{
                  users = [ "rxiao" ];
                  commands = [{
                    command = "/run/current-system/sw/bin/nixos-rebuild";
                    options = [ "NOPASSWD" ];
                  }];
                }];
              }
            ];
          });
          # amd ryzen 3950x
          dante = nixpkgs.lib.nixosSystem (makeSystemModule {
            hostName = "dante";
            extraModules = [
              ({ pkgs, lib, modulesPath, ... }:
                {
                  networking.hostId = "00000000"; # replace: run `head -c 8 /etc/machine-id` on dante
                  environment.systemPackages = with pkgs; [
                    audacity
                    postgresql
                    go-migrate
                    temporal
                    temporal-cli
                  ];
                  programs.steam = {
                    enable = true;
                    remotePlay.openFirewall = true; # Open ports in the firewall for Steam Remote Play
                    dedicatedServer.openFirewall = true; # Open ports in the firewall for Source Dedicated Server
                  };
                  home-manager.users.rxiao = { ... }: {
                    programs.bash.sessionVariables = {
                      MOZ_ENABLE_WAYLAND = "0";
                    };
                  };
                })
              (makeStorageModule {
                swapDevice = "/dev/disk/by-uuid/45c86fa9-ddbf-45c6-96a6-220fac48667c";
                bootDevice = "/dev/disk/by-uuid/B9A1-4A5D";
                extraPools = [ "dante" "tank" ];
              })
              amdCpuModule
              printerModule
              (makeServerModule { })
              nvidiaModule
              (makePython3Module { })
              desktopAppsModule
              googleSDKPackageModule
              { environment.systemPackages = [ qwen4-12g qwen4-code ]; }
            ];
          });
        };
    };
}
