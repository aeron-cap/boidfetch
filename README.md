# boidfetch

A terminal boids flocking simulation with live system info, written in Go.

<img width="1358" height="792" alt="boidfetch demo" src="https://github.com/user-attachments/assets/41f5eaa2-944c-45c9-867d-e72261358d5d" />

## Features

- Flocking behavior: separation, alignment, and cohesion
- Predator/prey dynamics — predators chase, boids flee
- Spawn boids and predators with mouse clicks
- Live system info panel (user, OS, kernel, uptime, memory, and more)
- Real-time rendering in the terminal using [tcell](https://github.com/gdamore/tcell)

## Installation

### Homebrew (macOS/Linux)

```bash
brew tap aeron-cap/tap
brew install boidfetch
```

### Go

Requires [Go](https://go.dev/dl/) 1.25 or later:

```bash
go install github.com/aeron-cap/boidfetch@latest
```

Make sure `$(go env GOPATH)/bin` is on your `PATH`, then run `boidfetch`.

Prebuilt binaries for Linux, macOS, and Windows are on
[GitHub Releases](https://github.com/aeron-cap/boidfetch/releases), with a
`checksums.txt` for verification.

## Usage

```bash
boidfetch -n 200 --fps 60
```

| Flag | Default | Description |
| --- | --- | --- |
| `-n`, `--boids` | 100 | starting number of boids (capped at 1000) |
| `--fps` | 30 | simulation frames per second |
| `-v`, `--version` | | print version and exit |
| `-h`, `--help` | | print usage |

| Key / click | Action |
| --- | --- |
| Left click | spawn boid |
| Right click | spawn predator |
| `space` / `p` | pause / resume |
| `r` | reset flock |
| `h` | toggle UI |
| `q` / `Esc` | quit |

## Building from source

```bash
git clone https://github.com/aeron-cap/boidfetch.git
cd boidfetch
go build -o boidfetch .
```

Stamp a release version with `-ldflags "-X main.version=v0.1.0"` (unstamped
builds report `dev`).

Releases follow pre-1.0 [SemVer](https://semver.org/): tags are `v0.x.y`;
breaking changes and new features bump the minor, fixes bump the patch.

## Notes

- The system-info panel is Linux-specific (`/proc/uptime`, `/etc/os-release`,
  `/proc/meminfo`), so on macOS/Windows some lines show `unknown`.
- Written as a small learning project to explore Go. PRs welcome.

```
           \\
   \\      (o>
   (o>     //\
___(())____V_/_____ birb
   ||      ||
           ||
```
