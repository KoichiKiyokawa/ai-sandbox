# mise daemons デモ

[mise daemons](https://mise.jdx.dev/daemons.html)（experimental）で
**postgres / redis / api(Go)** をコンテナなしで起動する最小構成です。
プロセスの監視は [pitchfork](https://pitchfork.jdx.dev/) が行います。

## 使い方

```bash
mise trust
mise daemons start          # ツールの導入 → 起動 → ready になるまで待つ
mise run hit                # API を叩く（止まっていれば先に起動する）
mise run psql               # DB に接続

mise daemons                # 一覧と状態
mise daemons urls           # ポート
mise daemons logs api -n 50
mise daemons start infra    # postgres と redis だけ起動
mise daemons stop
```

`mise run hit` を繰り返すと postgres と redis のカウンタが増えます。
stop / start してもデータは残ります。

## ポイント

- `postgres` / `redis` はプリセット。`DATABASE_URL` や `REDIS_URL` は mise が export する
- `api` は `depends` で DB の ready を待ち、`init` でスキーマ適用とビルドをしてから起動する。
  `init` は起動のたびに走るので冪等にしておく
- コードを変えたら `mise daemons restart api`

## git worktree で並列起動

`port = "auto"` により、ポート・デーモン ID・データが worktree ごとに分かれます。設定の変更は不要です。

|          | main checkout | linked worktree |
| -------- | ------------- | --------------- |
| postgres | 5432          | 5433〜5943      |
| redis    | 6379          | 6380〜6890      |
| api      | 4000          | 4001〜4511      |

ポートはパスから決まり、使用中でも別のポートには逃げません。
衝突したら `mise.local.toml` でデーモンを再宣言します。

## データの場所と片付け

データはリポジトリ外の `~/.local/state/mise/daemons/<hash>/` にあります
（`mise daemons ls --json` の `data_dir`）。
worktree を消しても残るため、次の手順で片付けます。

```bash
mise daemons stop             # worktree を消す前に
git worktree remove <path>
mise daemons prune --dry-run  # 確認してから
mise daemons prune
```
