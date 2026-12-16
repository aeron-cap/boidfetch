# Packaging templates (issue #19) — maintainer runbook

> **Status (2026-12-16): v0.1.0 released; Homebrew tap published.**
> - GitHub Release `v0.1.0` exists with real artifacts + `checksums.txt`;
>   all versions/hashes below are filled from it (no placeholders left).
> - Homebrew: published in `aeron-cap/homebrew-tap` (`Formula/boidfetch.rb`).
> - AUR: `PKGBUILD` ready with real values; still needs `makepkg
>   --printsrcinfo > .SRCINFO` + push from the maintainer's AUR account
>   (makepkg is unavailable on the dev VM).
> - Scoop: manifest ready; bucket not created yet (publish on demand).

## Why these are only templates (blocked chain)

Issue #19 (package manager distribution) is **blocked by #18**
(GoReleaser releases), and #18 is blocked by #17 (versioning). At the
time these templates were prepared:

- No git tags or GitHub releases exist (`git tag -l` is empty), so there
  is no release tarball to checksum or download.
- No GoReleaser config exists in the repo (no `.goreleaser*` file), so
  release artifact names are not yet fixed.
- `main.go` has no `-v` flag / `main.version` variable yet, so the
  `ldflags "-X main.version=..."` build lines and the Homebrew `test`
  block (`boidfetch -v`) encode the *expected* #17 contract, not current
  behaviour. Confirm the variable name against whatever #17 lands.

These files can be prepared now because their shape does not depend on
#18's output. Publishing them cannot: real values only exist after the
first GoReleaser release. Creating the external tap / AUR / bucket
repos is also out of scope for this repo — they are separate repos,
owned by the maintainer's accounts, and must be created manually.

## Files and where each belongs

| File here | Belongs in | Published as |
| --- | --- | --- |
| `homebrew/boidfetch.rb` | Separate tap repo `aeron-cap/homebrew-tap`, at `Formula/boidfetch.rb` | `brew install aeron-cap/tap/boidfetch` |
| `aur/PKGBUILD` | Separate AUR repo `ssh://aur@aur.archlinux.org/boidfetch.git` (only `PKGBUILD` + `.SRCINFO` are committed there) | `yay -S boidfetch` / `makepkg -si` from the AUR clone |
| `scoop/boidfetch.json` | Separate Scoop bucket repo (maintainer's bucket, not this repo), at the bucket root as `boidfetch.json` | `scoop bucket add <bucket>` then `scoop install boidfetch` |

All three templates currently build/install from the GitHub source
tarball pattern `archive/refs/tags/v<version>.tar.gz` (Scoop points at
a Windows zip under `releases/download/...`). **That naming is a
placeholder** until #18 fixes the real GoReleaser artifact names —
reconcile the URLs on release day, and switch Homebrew/Scoop to binary
artifacts if #18 ships them.

## Placeholders (do not publish as-is)

| Placeholder | Where | Replaced by |
| --- | --- | --- |
| `version "0.1.0"` | `homebrew/boidfetch.rb` | Released version (GoReleaser `brews:` block, see below) |
| `pkgver=0.1.0` | `aur/PKGBUILD` | Released version |
| `"version": "0.1.0"` | `scoop/boidfetch.json` | Released version (also update the version inside `url`) |
| 64 zeros as sha256 | `homebrew/boidfetch.rb`, `aur/PKGBUILD` `sha256sums` | Real SHA-256 of the release tarball from #18 |
| 64 zeros as hash | `scoop/boidfetch.json` | Real SHA-256 of the Windows zip from #18 |
| `boidfetch_Windows_x86_64.zip` in URL | `scoop/boidfetch.json` (+ `autoupdate`) | Actual #18 Windows artifact name |
| `.SRCINFO` (absent) | `aur/` | Generated file — see checklist; never hand-write it |

The all-zeros digests are deliberately fake-looking so they cannot be
mistaken for real checksums. The Scoop manifest repeats this in its
`notes` field, because JSON has no comments.

## GoReleaser (`brews:` block from #18) vs manual

When #18 lands, check its config before assuming this table:

- **Homebrew:** GoReleaser's `brews:` block normally *generates and
  bumps* the formula in the tap repo on each release (version, URL, and
  checksum computed from the release archives). If #18 configures that,
  this hand-written template is superseded — delete/reconcile it rather
  than maintaining two formulas. This template is the fallback/manual
  shape and the specification for what the generated formula must
  contain (class `Boidfetch`, MIT, `bin.install "boidfetch"`, `-v` test).
- **AUR / Scoop:** treat as manual unless #18's landed config proves
  otherwise. The steps below assume manual updates: bump the version,
  paste the real digest, regenerate `.SRCINFO` (AUR), push to the
  external repo.

## Scope decision: Homebrew + AUR first, Scoop only on request

Demand-first: publish **Homebrew and AUR first** — the macOS/Linux
developer audience for a terminal tool. The Scoop template is prepared
so the shape is ready, but only publish it **if Windows demand appears**
(and a Windows build is verified in #18). Do not create a bucket just
because the template exists.

## Release-day checklist (requires #18 shipped + manual external steps)

1. **#17 landed:** confirm the version variable name and `-v` output
   format. Adjust `ldflags "-X main.version=..."` in `boidfetch.rb` and
   `PKGBUILD`, and the formula `test` block, if #17 chose differently.
2. **#18 landed and first release cut:** note the exact artifact names
   and real SHA-256 digests from the release. Align the URLs here (and
   the Scoop artifact name / possible `architecture:` block) with them.
3. **Fill placeholders:** bump `version` / `pkgver` / Scoop `version`
   (and the version inside the Scoop `url`) to the released version;
   replace every all-zeros digest with the real one. Remove the TODO
   comments/notes when the values are real.
4. **Homebrew:** [done for v0.1.0] copy `boidfetch.rb` to
   `Formula/boidfetch.rb` in
   `aeron-cap/homebrew-tap`, audit/test it (`brew audit`, `brew test`)
   on a machine with Homebrew, commit and push the tap repo, then smoke
   test `brew install aeron-cap/tap/boidfetch`.
5. **AUR:** on an Arch machine (or container) with `makepkg`, copy
   `PKGBUILD` into a clone of `ssh://aur@aur.archlinux.org/boidfetch.git`,
   run `makepkg --printsrcinfo > .SRCINFO`, verify with a clean build
   (`makepkg -si` / clean chroot), then commit `PKGBUILD` + `.SRCINFO`
   and push. Only the maintainer's AUR account can push.
6. **Scoop (only if requested):** copy `boidfetch.json` to the bucket
   root, verify on Windows with `scoop install` from that bucket.
7. **Smoke test each published channel** and remove the "TEMPLATE ONLY"
   warnings in each file at publish time (they live in the copies in the
   external repos; this repo's copies can then be updated to match or
   deleted in favour of the GoReleaser-generated formula).

## Validation at template time (honest record)

Run when these templates were added, on the machine that authored them:

- `bash -n packaging/aur/PKGBUILD` — **ran, OK** (syntax only; this does
  not build the package).
- `python3 -c 'import json; json.load(...)'` on
  `packaging/scoop/boidfetch.json` — **ran, OK** (valid JSON; placeholder
  values not verified against any release, because none exists).
- `ruby -c packaging/homebrew/boidfetch.rb` — **ran 2026-12-16 via mise
  (`mise exec ruby@latest`, ruby 4.0.10): Syntax OK.** Also verified
  against the real v0.1.0 linux/amd64 tarball: sha256 matches the formula,
  binary is at the archive root, and `boidfetch -v` prints `0.1.0`
  (the formula test asserts this). Still NOT done: `brew audit` /
  `brew install` — no Homebrew on that machine; run on a Mac/Linux
  machine with Homebrew before relying on the tap.
- `makepkg --printsrcinfo` — **NOT run: `makepkg` is not available**
  (non-Arch machine), so **no `.SRCINFO` was generated**. Per the
  checklist, generate it on an Arch machine at publish time; do not
  hand-fabricate one.

No Go files were touched by this change, so no Go behaviour is affected.

## Explicitly not done here

- No external repos created (no `homebrew-tap`, no AUR repo, no Scoop
  bucket), nothing published, no tags or releases cut.
- No real versions, checksums, or hashes invented — placeholders only.
- Top-level `README.md` installation docs intentionally untouched;
  document the real install commands once the channels exist.
