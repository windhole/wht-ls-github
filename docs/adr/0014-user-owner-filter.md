# 0014. --user で GitHub オーナーのリポジトリだけ出す

Date: 2026-12-08
Status: Accepted

## Context

一覧は走査先直下を、名前のプレフィックス（`--proj` / `--wh`）以外では全部出す。特定の GitHub ユーザー配下だけ見たいが、オーナーはディレクトリ名からは分からない。

オーナーは `gh repo view` の結果にしかない。git 未初期化や GitHub 未連携にはオーナーがない。

## Decision

- `--user NAME` を追加する。未指定、または空白だけなら絞らない。
- 判定は `gh repo view --json isPrivate,isArchived,owner` の `owner.login`。大文字小文字は区別しない。
- NAME に一致しないもの、owner が取れないもの、git 未初期化、GitHub 未連携は出さない。
- `--proj` / `--wh` とは同時に付けられる。名前側は従来どおり和集合で、その結果をオーナーでさらに絞る。
- archive の扱いは ADR-0012 のまま。一致しても `--all` が無ければ出さない。

## Consequences

- `--user` を付けると、`🚫 no git` と `☁️ no GitHub` の行は出ない。
- Organization の login も同じフィールドなので、組織名を渡すとその配下だけ出る。
- 不一致のリポジトリでも、判定前に走っている `git fetch` は止めない。
