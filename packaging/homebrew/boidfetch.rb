# TEMPLATE ONLY — NOT PUBLISHED. See ../README.md (packaging runbook).
#
# This file is prepared in-repo now; it belongs in the separate tap repo
# `aeron-cap/homebrew-tap` as `Formula/boidfetch.rb`. Nothing here is
# published from this repository.
#
# Blocked by issue #18 (GoReleaser releases do not exist yet, so there is
# no real release tarball or checksum to reference) and by issue #17
# (the `-v` flag / `main.version` variable used below do not exist yet).
#
# TODO (release day, once #18 ships):
#   * Bump `version` to the released version (GoReleaser's `brews:` block
#     from #18 would normally generate/bump this formula automatically —
#     reconcile this template with that generated output instead of
#     maintaining both).
#   * Replace the placeholder sha256 below with the real digest of the
#     release tarball. The all-zeros value is an obvious placeholder,
#     NOT a real checksum — do not publish it as-is.
#   * Confirm the url matches the actual #18 release artifact naming.
#   * Confirm the ldflags variable name (`main.version`) matches #17.

class Boidfetch < Formula
  desc "Terminal boid simulation with system info, written in Go"
  homepage "https://github.com/aeron-cap/boidfetch"
  version "0.1.0" # TODO: bump per release (see header comment)
  url "https://github.com/aeron-cap/boidfetch/archive/refs/tags/v#{version}.tar.gz"
  sha256 "0000000000000000000000000000000000000000000000000000000000000000" # TODO: fill per-release via GoReleaser (issue #18)
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", "-trimpath", "-ldflags", "-X main.version=#{version}", "-o", "boidfetch", "."
    bin.install "boidfetch"
  end

  test do
    # Depends on #17's `-v` flag, which does not exist in main.go yet.
    assert_match version.to_s, shell_output("#{bin}/boidfetch -v")
  end
end
