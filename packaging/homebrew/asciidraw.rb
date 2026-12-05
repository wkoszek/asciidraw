class Asciidraw < Formula
  desc "Terminal drawing tool for boxes, arrows, tables and mockups"
  homepage "https://github.com/wkoszek/asciidraw"
  url "https://github.com/wkoszek/asciidraw/archive/refs/tags/v0.5.0.tar.gz"
  sha256 "952fa40434aaff3f53aaed2d6b4e9235718332bfa10b7317bed7c674daafab62"
  license "BSD-2-Clause"
  head "https://github.com/wkoszek/asciidraw.git", branch: "main"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=#{version}")
    man1.install "asciidraw.1"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/asciidraw --version")

    (testpath/"box.adraw").write <<~YAML
      version: 2
      pages:
        - objects:
            - kind: box
              style: line
              x0: 0
              y0: 0
              x1: 9
              y1: 2
              text:
                - hi
    YAML
    system bin/"asciidraw", "export", "box.adraw", "box.md"
    assert_match "┌────────┐", (testpath/"box.md").read
  end
end
