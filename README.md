## Boids implementation written in Go + Sysinfo fetching

- Fetches system information.
- This uses the tcell library for terminal rendering.
- The mini project was developed for learning purposes and to explore the Go programming language.

### Installation
Requires [Go](https://go.dev/dl/) 1.25 or later.

```bash
go install github.com/aeron-cap/boidfetch@latest
```

This builds the binary and places it in `$GOBIN` (or `$GOPATH/bin` if `$GOBIN` isn't set). Make sure that directory is on your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Add that line to your `~/.bashrc` (or `~/.zshrc`) to make it persistent, then reload:

```bash
source ~/.bashrc
```

Verify it's installed:

```bash
boidfetch
```

### Homebrew (macOS/Linux)

```bash
brew tap aeron-cap/tap
brew install boidfetch
```

Prebuilt binaries from the [Homebrew tap](https://github.com/aeron-cap/homebrew-tap) (sourced from GitHub Releases). On macOS/Windows the system-info panel is Linux-specific, so some lines may show `unknown`.

### Building from source

```bash
git clone https://github.com/aeron-cap/boidfetch.git
cd boidfetch
go build -o boidfetch .
```

To stamp a release version into the binary at build time, pass it via `-ldflags`:

```bash
go build -ldflags "-X main.version=v0.1.0" -o boidfetch .
boidfetch --version
# v0.1.0
```

Builds without `-ldflags` report `dev`.

### Versioning

`boidfetch` follows [Semantic Versioning](https://semver.org/) and is pre-1.0, so releases are tagged `v0.x.y`:

- Breaking changes bump the minor version (e.g. `v0.1.0` → `v0.2.0`).
- New features bump the minor version (e.g. `v0.1.0` → `v0.2.0`).
- Bug fixes bump the patch version (e.g. `v0.1.0` → `v0.1.1`).

The version embedded in a binary (see `-v` / `--version` below) should match its git tag.

### Releases

Prebuilt binaries for Linux, macOS, and Windows (amd64/arm64) are attached to [GitHub Releases](https://github.com/aeron-cap/boidfetch/releases) as `tar.gz` archives (`.zip` on Windows), with a `checksums.txt` for verification.

Note: the system-info panel is Linux-specific — it reads `/proc/uptime`, `/etc/os-release`, and `/proc/meminfo`. On macOS/Windows binaries some lines therefore show `unknown` (or fall back to the OS name).

### Options

```bash
boidfetch -n 200 --fps 60
```

| Flag | Default | Description |
| --- | --- | --- |
| `-n`, `--boids` | 100 | starting number of boids (capped at 1000) |
| `--fps` | 30 | simulation frames per second |
| `-v`, `--version` | | print version and exit |
| `-h`, `--help` | | print usage |

### Main Features
- Boid simulation with basic flocking behavior.
- Real-time rendering in the terminal using tcell.
- Configurable parameters for boid behavior (e.g., separation, alignment, cohesion) (in code, i wont be doing args type for configuration yet).
- Predator and prey dynamics.
- Can add new boids/predators using mouse clicks.

### Future
- Performance improvements for larger flocks.
- More system info to display.
- Implement a different rendering option in the terminal for smoother movement and better visuals.

### Contributing
- Feel free to contribute by making a PR~

```
           \\
   \\      (o>
   (o>     //\
___(())____V_/_____ birb
   ||      ||
           ||
```

### Demo
<img width="1358" height="792" alt="boidfetch" src="https://github.com/user-attachments/assets/41f5eaa2-944c-45c9-867d-e72261358d5d" />
