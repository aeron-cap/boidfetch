# Published copy lives in aeron-cap/homebrew-tap as Formula/boidfetch.rb.
# This in-repo copy is the source of truth; keep the two in sync.
# Values below are for the v0.1.0 GitHub Release (see checksums.txt there).
# Note: .goreleaser.yaml has no `brews:` block yet, so this formula is
# maintained manually per release (version + the four sha256s).

class Boidfetch < Formula
  desc "Terminal boid simulation with system info, written in Go"
  homepage "https://github.com/aeron-cap/boidfetch"
  version "0.1.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/aeron-cap/boidfetch/releases/download/v#{version}/boidfetch_#{version}_darwin_arm64.tar.gz"
      sha256 "6e11ad5fd06e33f37ccc2f1c33f9800f14765b9a8e70fab08f31ae883f3062a8"
    end

    on_intel do
      url "https://github.com/aeron-cap/boidfetch/releases/download/v#{version}/boidfetch_#{version}_darwin_amd64.tar.gz"
      sha256 "66e43aaf7e65f6ada7a329d5a00895b7eb8a53948522f62ef2dc7c30bae91205"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/aeron-cap/boidfetch/releases/download/v#{version}/boidfetch_#{version}_linux_arm64.tar.gz"
      sha256 "610359fc6207184d7d6bce350f2f9eb7584599bf7fbca782c6ae9db1efa70730"
    end

    on_intel do
      url "https://github.com/aeron-cap/boidfetch/releases/download/v#{version}/boidfetch_#{version}_linux_amd64.tar.gz"
      sha256 "19a07043d2251be96adc32e2feb6b5ce4f14183b2976ab717e61f5dc3675b165"
    end
  end

  def install
    bin.install "boidfetch"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/boidfetch -v")
  end
end
