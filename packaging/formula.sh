#!/usr/bin/env bash
# tharaguc/homebrew-tapに置くformulaを標準出力に出す。
# 使い方: packaging/formula.sh <バージョン（例: 0.1.1）> <checksums.txt>
set -euo pipefail
version=$1
checksums=$2

source_for() {
  local file="sakki_${version}_$1.tar.gz" sha
  sha=$(awk -v f="$file" '$2 == f { print $1 }' "$checksums")
  [[ $sha =~ ^[0-9a-f]{64}$ ]] || { echo "sha256が見つかりません: $file" >&2; return 1; }
  echo "      url \"https://github.com/tharaguc/sakki/releases/download/v$version/$file\""
  echo "      sha256 \"$sha\""
}
darwin_arm64=$(source_for darwin_arm64)
darwin_amd64=$(source_for darwin_amd64)
linux_arm64=$(source_for linux_arm64)
linux_amd64=$(source_for linux_amd64)

cat <<RUBY
# tharaguc/sakkiのリリース時に自動生成される。直接編集しない。
class Sakki < Formula
  desc "Pick a recent command from your shell history"
  homepage "https://github.com/tharaguc/sakki"
  license "MIT"

  on_macos do
    on_arm do
$darwin_arm64
    end
    on_intel do
$darwin_amd64
    end
  end

  on_linux do
    on_arm do
$linux_arm64
    end
    on_intel do
$linux_amd64
    end
  end

  def install
    bin.install "sakki"
  end

  def caveats
    <<~EOS
      ==================================================
        あと1ステップ / One more step:

            sakki setup

        Ctrl+R で使えるようになります / Enables Ctrl+R
      ==================================================
    EOS
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/sakki --version")
    assert_match "bindkey", shell_output("#{bin}/sakki init zsh")
  end
end
RUBY
