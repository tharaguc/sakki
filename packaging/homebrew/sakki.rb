# 下書き。公開時にtharaguc/homebrew-tapのFormula/sakki.rbへ置く。
# sha256は、タグを付けた後のソースから計算して書き換える。
class Sakki < Formula
  desc "Pick a recent command from your shell history"
  homepage "https://github.com/tharaguc/sakki"
  url "https://github.com/tharaguc/sakki/archive/refs/tags/v0.1.0.tar.gz"
  sha256 "0000000000000000000000000000000000000000000000000000000000000000"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=#{version}")
  end

  def caveats
    <<~EOS
      Add this line to the end of ~/.zshrc:
        eval "$(sakki init zsh)"
    EOS
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sakki --version")
    assert_match "bindkey", shell_output("#{bin}/sakki init zsh")
  end
end
