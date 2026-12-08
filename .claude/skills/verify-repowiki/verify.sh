#!/usr/bin/env bash
# repowiki の CLI を、使う人と同じ手順で動かして証拠を残す補助スクリプト。
# 使い方は同じディレクトリの SKILL.md を参照。
set -u

ROOT=$(git -C "$(dirname "$0")" rev-parse --show-toplevel) || exit 1
VDIR="$ROOT/.verify"
DEFAULT_FIXTURE="internal/analyze/golang/testdata/simple"

die() { echo "verify.sh: $*" >&2; exit 2; }

run_dir() {
  [ -n "${1:-}" ] || die "RUN_ID を指定する"
  local d="$VDIR/runs/$1"
  [ -d "$d" ] || die "実行 $1 は存在しない（$d）"
  echo "$d"
}

cmd_setup() {
  local fixture=${1:-$DEFAULT_FIXTURE}
  [ -f "$ROOT/$fixture/go.mod" ] || die "$fixture に go.mod がない"
  local id
  id=$(date +%Y%m%d-%H%M%S)-$$
  local d="$VDIR/runs/$id"
  mkdir -p "$d/bin" "$VDIR/evidence/$id" || exit 1
  (cd "$ROOT" && go build -o "$d/bin/repowiki.exe" ./cmd/repowiki) || { echo "verify.sh: ビルドに失敗" >&2; exit 1; }
  cp -r "$ROOT/$fixture" "$d/target" || exit 1
  # 使い捨ての対象のコミットに使うダミーの作者。実在のアドレスではない。
  local email=verify@example.invalid # gitleaks:allow
  (
    cd "$d/target" &&
    git init -q &&
    git -c core.autocrlf=false add -A &&
    git -c user.name=verify -c user.email="$email" commit -qm fixture &&
    go mod download
  ) || { echo "verify.sh: 対象の準備に失敗" >&2; exit 1; }
  {
    echo "fixture=$fixture"
    echo "head=$(git -C "$ROOT" rev-parse --short=12 HEAD)"
    echo "dirty=$(git -C "$ROOT" status --porcelain -- cmd internal go.mod go.sum | wc -l)"
  } > "$d/meta"
  cp "$d/meta" "$VDIR/evidence/$id/meta"
  echo "$id"
}

cmd_doctor() {
  local d
  d=$(run_dir "${1:-}") || exit 2
  local ok=0
  local head ver
  head=$(git -C "$ROOT" rev-parse --short=12 HEAD)
  if [ -x "$d/bin/repowiki.exe" ]; then
    ver=$("$d/bin/repowiki.exe" --version 2>&1)
    echo "binary:  $ver"
    case "$ver" in *"$head"*) ;; *) echo "NG: バイナリが HEAD ($head) から作られていない。setup をやり直す"; ok=1;; esac
  else
    echo "NG: バイナリがない"; ok=1
  fi
  if git -C "$d/target" rev-parse --git-dir >/dev/null 2>&1 &&
     [ "$(git -C "$d/target" rev-parse --show-toplevel)" = "$(cd "$d/target" && pwd -W 2>/dev/null || pwd)" ]; then
    echo "target:  $d/target（独立した git リポジトリ）"
  else
    echo "NG: 対象が独立した git リポジトリでない"; ok=1
  fi
  echo "go:      $(go version)"
  if [ -n "${GOROOT:-}" ]; then
    echo "GOROOT:  $GOROOT（PATH の go と版が違うと generate と check は解析前に失敗する）"
  fi
  if command -v claude >/dev/null 2>&1; then
    echo "claude:  $(claude --version 2>&1)（LLM を使う generate のときだけ要る）"
  else
    echo "claude:  なし（LLM を使う generate は検証できない）"
  fi
  [ $ok -eq 0 ] && echo "doctor: OK"
  return $ok
}

# run <RUN_ID> <名前> -- <repowiki の引数...>
# 対象のディレクトリで repowiki を実行し、コマンド、標準出力、標準エラー、終了コードを証拠に残す。
cmd_run() {
  local id=${1:-} name=${2:-}
  local d
  d=$(run_dir "$id") || exit 2
  [ -n "$name" ] || die "証拠の名前を指定する"
  shift 2
  [ "${1:-}" = "--" ] && shift
  local e="$VDIR/evidence/$id/$name"
  mkdir -p "$e"
  printf '%q ' repowiki "$@" > "$e/cmd.txt"; echo >> "$e/cmd.txt"
  (cd "$d/target" && "$d/bin/repowiki.exe" "$@" > "$e/stdout.txt" 2> "$e/stderr.txt")
  local code=$?
  echo "$code" > "$e/exit.txt"
  echo "== $name: exit $code"
  echo "-- stdout"; cat "$e/stdout.txt"
  echo "-- stderr"; cat "$e/stderr.txt"
  return 0
}

# snap <RUN_ID> <名前> <対象からの相対パス...>
# 対象のディレクトリにあるファイルやディレクトリを証拠にコピーする。
cmd_snap() {
  local id=${1:-} name=${2:-}
  local d
  d=$(run_dir "$id") || exit 2
  [ -n "$name" ] || die "証拠の名前を指定する"
  shift 2
  local e="$VDIR/evidence/$id/$name"
  mkdir -p "$e"
  local p
  for p in "$@"; do
    mkdir -p "$e/$(dirname "$p")"
    cp -r "$d/target/$p" "$e/$p" || die "$p をコピーできない"
  done
  (cd "$d/target" && find "$@" -type f | sort) > "$e/files.txt"
  echo "== $name: $(wc -l < "$e/files.txt") files"
}

cmd_cleanup() {
  local id=${1:-}
  [ -n "$id" ] || die "RUN_ID を指定する"
  case "$id" in */*|..|.) die "不正な RUN_ID" ;; esac
  rm -rf "$VDIR/runs/$id"
  echo "removed $VDIR/runs/$id（証拠は $VDIR/evidence/$id に残る）"
}

sub=${1:-}
shift || true
case "$sub" in
  setup)   cmd_setup "$@" ;;
  doctor)  cmd_doctor "$@" ;;
  run)     cmd_run "$@" ;;
  snap)    cmd_snap "$@" ;;
  cleanup) cmd_cleanup "$@" ;;
  *) echo "usage: verify.sh setup [fixture] | doctor ID | run ID NAME -- ARGS... | snap ID NAME PATH... | cleanup ID" >&2; exit 2 ;;
esac
