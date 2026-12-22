# mise daemons デモ

[mise daemons](https://mise.jdx.dev/daemons.html)（experimental）で
**postgres / redis / api(Go) / web(Solid 2)** をコンテナなしで起動する最小構成です。
プロセスの監視は [pitchfork](https://pitchfork.jdx.dev/) が行います。

## 使い方

```bash
mise trust
mise daemons start          # ツールの導入 → 起動 → ready になるまで待つ
open http://127.0.0.1:5173  # web（+1 ボタンでカウンタが増える）
mise run hit                # API を叩く（止まっていれば先に起動する）
mise run psql               # DB に接続
mise run check              # go vet と vp check

mise daemons                # 一覧と状態
mise daemons urls           # ポート
mise daemons logs api -n 50
mise daemons start infra    # postgres と redis だけ起動
mise daemons stop
```

画面の +1 か `mise run hit` で postgres と redis のカウンタが増えます。
stop / start してもデータは残ります。

## ポイント

- `postgres` / `redis` はプリセット。`DATABASE_URL` や `REDIS_URL` は mise が export する
- `api` は `depends` で DB の ready を待ち、`init` でスキーマ適用とビルドをしてから起動する。
  `init` は起動のたびに走るので冪等にしておく
- Go のコードを変えたら `mise daemons restart api`。web は HMR で反映される
- `web` は Solid 2 の start mode（`@solidjs/vite-plugin` の `start: true`）を Vite+ (`vp dev`) で動かす。
  エントリや `index.html` はプラグインが用意する
- web はブラウザから `VITE_API_URL` の API を直接呼び、api は `CORS_ORIGIN` を許可する。
  どちらも `mise.toml` の `[env]` がポートから組み立てる。本番はビルド時に `VITE_API_URL`、
  api の起動時に `CORS_ORIGIN` を渡すだけでよい。
  `mise x` / `mise run` の中では `[env]` がシェルの値を上書きするので、本番用は mise の外で渡すか
  `mise x -- sh -c 'VITE_API_URL=https://api.example.com pnpm exec vp build'` のように後から渡す
- web のパッケージ管理は pnpm。`vite-plus` は `web/package.json` の devDependencies にあり、
  `vite` を Vite+ 版に差し替える指定は `web/pnpm-workspace.yaml` の catalog / overrides にある

## git worktree で並列起動

`port = "auto"` により、ポート・デーモン ID・データが worktree ごとに分かれます。設定の変更は不要です。

|          | main checkout | linked worktree |
| -------- | ------------- | --------------- |
| postgres | 5432          | 5433〜5943      |
| redis    | 6379          | 6380〜6890      |
| api      | 4000          | 4001〜4511      |
| web      | 5173          | 5174〜5684      |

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
