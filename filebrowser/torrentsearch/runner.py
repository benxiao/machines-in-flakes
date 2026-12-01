# Runs one qBittorrent search plugin. filebrowser starts it inside a
# bubblewrap sandbox (network only, no access to the filesystem beyond
# /nix/store and this directory), one process per plugin per request.
#
#   runner.py search   <engine> <query> <category>
#       plugin prints result lines on stdout:
#       link|name(percent-encoded)|size|seeds|leech|engine_url|desc_link|pub_date
#       exit code 3 = the plugin doesn't support that category
#   runner.py info     <engine>
#       prints {"name", "url", "categories"} as JSON
#   runner.py download <engine> <link>
#       resolves a non-magnet result link through the plugin's
#       download_torrent() and prints {"magnet": ...} or {"torrent_b64": ...}
#
# nova3/ holds helpers.py, novaprinter.py and socks.py copied unmodified from
# qbittorrent/qBittorrent src/searchengine/nova3 at commit
# e6b69eb4b532146b34177b405734d36ff7624762. Plugins live in engines/.

import base64
import contextlib
import importlib
import io
import json
import os
import sys
import urllib.parse

here = os.path.dirname(os.path.abspath(__file__))
# engines/ goes last so a plugin file named like a stdlib or nova3 module
# (json.py, helpers.py) can't shadow it; such a plugin just fails to load.
sys.path.insert(0, os.path.join(here, "nova3"))
sys.path.append(os.path.join(here, "engines"))


def load(engine):
    mod = importlib.import_module(engine)
    if not os.path.dirname(getattr(mod, "__file__", "") or "").endswith("engines"):
        raise SystemExit(f"{engine}.py is shadowed by a built-in module of the same name; rename the plugin")
    cls = getattr(mod, engine, None)
    if not isinstance(cls, type):
        raise SystemExit(f"{engine}.py must define a class named {engine} (qBittorrent requires the file and class names to match)")
    return cls


def cmd_search(engine, query, category):
    cls = load(engine)
    if category not in cls.supported_categories:
        print(f"category {category!r} not supported", file=sys.stderr)
        return 3
    # Plugins expect the query already escaped, the way nova2.py passes it.
    cls().search(urllib.parse.quote(query), category)
    return 0


def cmd_info(engine):
    cls = load(engine)
    print(json.dumps({
        "name": str(cls.name),
        "url": str(cls.url),
        "categories": sorted(str(c) for c in cls.supported_categories),
    }))
    return 0


def cmd_download(engine, link):
    obj = load(engine)()
    buf = io.StringIO()
    if hasattr(obj, "download_torrent"):
        with contextlib.redirect_stdout(buf):
            obj.download_torrent(link)
    else:
        from helpers import download_file
        buf.write(download_file(link))
    # download_torrent prints "<magnet-or-temp-path> <original url>"
    first = buf.getvalue().strip().split(" ", 1)[0]
    if first.startswith("magnet:"):
        print(json.dumps({"magnet": first}))
        return 0
    if first and os.path.isfile(first):
        with open(first, "rb") as f:
            data = f.read()
        print(json.dumps({"torrent_b64": base64.b64encode(data).decode()}))
        return 0
    print(f"plugin returned nothing usable: {buf.getvalue()[:200]!r}", file=sys.stderr)
    return 1


def main():
    mode, args = sys.argv[1], sys.argv[2:]
    if mode == "search":
        return cmd_search(*args)
    if mode == "info":
        return cmd_info(*args)
    if mode == "download":
        return cmd_download(*args)
    print(f"unknown mode {mode!r}", file=sys.stderr)
    return 2


if __name__ == "__main__":
    sys.exit(main())
