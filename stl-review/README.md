# stl-review

3D viewer + annotation tool for the print-design loop: view a part, diff it against an earlier
version, and leave notes pinned to exact model coordinates for Claude to act on.

Runs on athena at `http://athena:10095` (declared in `flake.nix` via `makeGoService`).

## Projects

Any `~/<project>/stl/` directory is a project, even an empty one. Files named `<part>_v<N>.stl` group into a part with
versions; `scan/` and `ref/` subdirectories hold reference meshes (e.g. a 3D scan) to compare against.
The page polls every 3 s: when a newer version of the part on screen appears, it switches to it and
diffs against the previous one automatically.

**New project…** at the bottom of the project menu creates an empty `~/<name>/stl/`. The page shows it
as an empty bed with an upload button, and switches to its first part as soon as one is uploaded or a
release script saves one there. A name that is already a directory in `~` is refused, so an unrelated
folder never gains an `stl/` subdirectory.

```bash
curl -X POST localhost:10095/api/projects -d '{"name":"gps-mount"}'
# {"name":"gps-mount","dir":"/home/rxiao/gps-mount","parts":[],...}
```

## Parametric parts

A part with a build123d script at `~/<project>/cad/<part>.py` (see `~/cad/README.md`) gets a
**Parameters** panel above the notes: edit values, press **Build**, and the new version opens diffed
against the one on screen. Each field shows what the compared version used when it differs. The
values shown are the ones the version on screen was built with (its sidecar), so stepping back to v3
and building gives v3's values plus your edits.

A build writes `<part>_v<N>.step` and `<part>_v<N>.params.json` beside the STL. The header's **STEP**
link downloads the STEP, and the part's JSON carries `step` and `build` (the sidecar: `params`,
`changed_from_defaults`, `note`, `volume_mm3`, `bbox_mm`, ...). Builds run as the service user via
`STLR_CAD_RUN` (`~/cad/bin/cadrun`), one at a time per project, with a 10-minute limit; without that
variable the panel is hidden.

```bash
curl -s 'localhost:10095/api/params?project=cadkit-demo&part=bracket'      # the script's --describe
curl -s -X POST localhost:10095/api/build -H 'Content-Type: application/json' \
  -d '{"project":"cadkit-demo","part":"bracket","values":{"thickness":3.0},"note":"note 12"}'
# {"path":"stl/bracket_v4.stl","project":"cadkit-demo","version":4,"result":{...}}
```

A failed build answers 422 with the script's error (the panel shows it); 409 means a build for that
project is already running.

## Uploading

The ⬆ button, or dropping files anywhere on the page, saves STLs into a project's `stl/` directory, or
into a new `~/<name>/stl/` directory for a new project. A single file can be saved as a new part or as
the next version of an existing part. The page then shows it, diffed against the previous version.

An upload never replaces a file, because notes refer to files by name. A name that belongs to an
existing part becomes that part's next version (`foo.stl` → `foo_v6.stl`), unless it asks for a version
number that is still free. Files must be valid STLs of at most 256 MiB.

```bash
curl --data-binary @foo.stl 'localhost:10095/api/upload?project=cam-adapter&name=foo.stl'
# {"path":"stl/foo_v6.stl","project":"cam-adapter"}
```

## Notes API

Every note stores the point (model mm, same frame as the CAD script), surface normal, optional second
point (measurements), camera pose, and a PNG screenshot with the point and text burned in.

```bash
# open notes for a project
curl -s 'localhost:10095/api/annotations?project=cam-adapter&status=open'
# screenshot (shot_file in the JSON): /var/lib/stl-review/shots/<id>.png

# after addressing a note in a new version
curl -s -X PATCH localhost:10095/api/annotations/12 \
  -d '{"status":"resolved","resolved_in":"stl/ascent_plus_lens_hood_v6.stl","reply":"Lip +0.5 mm (2.0 → 2.5)"}'
```

Filters: `project`, `part`, `file`, `status` (`open` | `resolved` | `wontfix`).

`images` lists pictures attached to the note (photos of a paper sketch, reference pictures), oldest
first: `{id, url, file}`, where `file` is the path on disk (`<shot dir>/img-<id>.jpg`). The page shrinks
them to JPEGs of at most 2400 px before upload.

```bash
curl --data-binary @sketch.jpg localhost:10095/api/annotations/12/images   # JPEG, PNG or WebP, ≤ 20 MiB
curl -X DELETE localhost:10095/api/images/3
```

`kind` is `pin`, `measure` (`point` → `point2`), `paint` (the Brush tool, current), `sketch`, or `circle` / `rect`
(older area notes, still displayed). Area notes carry `region`:
`centroid`, `size` and `bbox` (mm), `area_mm2`, average `normal`, up to 250 `samples` (surface points inside
the shape, from a ray grid), and `ndc` (the shape in the drawing camera's normalised coordinates, with
`camera` saved alongside). `point` is the sampled surface point nearest the centroid. The page re-projects
the shape from that camera, so the highlight lands on any version's surface.

A `sketch` region (the Sketch tool) holds freehand `strokes`: lists of `[x, y, z]` points in model mm,
all on one `plane` (`point`, `normal`, and in-plane axes `u` = right, `v` = up as seen when drawing).
`plane.on` is `section` when it was drawn on the section plane, or `view` for a plane facing the camera
through the surface under the first stroke. `extent_mm` is the size along `u` and `v`, `length_mm` the
total ink length. Project a point onto `u`/`v` (dot products) for 2D profile coordinates.

A `paint` region has `brush.dabs`: an ordered list of `[x, y, z, ±r, nx, ny, nz]` (mm). A surface point p
with normal n is painted when the **last** dab with `|p − (x,y,z)| < r` and `n · (nx,ny,nz) > 0` has a
positive r (negative = eraser). The normal test keeps the far side of a thin wall unpainted. `samples`,
`centroid`, `bbox`, `area_mm2` are computed from that rule on the version the note was made on.

## Frontend

`static/` is embedded into the binary. `static/vendor.js` is three.js + OrbitControls + STLLoader +
three-mesh-bvh bundled into one file by `jsbundle/build.sh` (committed, so the Nix build needs no network).
