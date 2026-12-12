# UTTC Hackathon — 次世代フリマアプリ

UTokyo Tech Club 10期ハッカソン(Webコース)の提出物。

## 構成

| ディレクトリ | 内容 | デプロイ先 |
|---|---|---|
| `backend/` | Go の API サーバー | Cloud Run |
| `frontend/` | React + TypeScript (Vite) | Vercel |
| `backend/migrations/` | MySQL のスキーマ | Cloud SQL |

## ローカルでの起動

Go、Node.js、Docker が必要。

```bash
docker compose up -d --wait
```

```bash
go -C backend run ./cmd/server
```

```bash
npm --prefix frontend install
```

```bash
npm --prefix frontend run dev
```

http://localhost:5173 を開くと商品一覧が表示される。

AI 機能は `GOOGLE_CLOUD_PROJECT` が無いと無効になる。ローカルで画面だけ確かめるときは、
Gemini を呼ばずに固定の応答を返すモードでバックエンドを起動する。

```bash
AI_BACKEND=fake go -C backend run ./cmd/server
```

## デモデータ

環境変数 `SEED_DEMO_PASSWORD` を付けて起動すると、デモ用のアカウント3人
(`demo-sakura` / `demo-kenta` / `demo-mio` `@example.com`)と商品8点、いいね、会話、購入を
一度だけ投入する。値は全デモアカウント共通のログイン用パスワードになる。
ローカル用の値は `backend/.env.example` にある。

```bash
AI_BACKEND=fake SEED_DEMO_PASSWORD=<パスワード> go -C backend run ./cmd/server
```

本番では Secret Manager にシークレット `SEED_DEMO_PASSWORD` を作り、Cloud Run の環境変数として参照する。

## テストと CI

`main` へのプッシュとプルリクエストで、GitHub Actions(`.github/workflows/ci.yml`)が
バックエンドの `gofmt`・`go vet`・`go test` と、フロントエンドの lint・ビルドを実行する。

```bash
go -C backend test ./...
```

## デプロイ

### バックエンド(Cloud Run)

`main` へのプッシュで Cloud Build が `backend/Dockerfile` をビルドし、Cloud Run の
サービス `uttc-hackathon-api`(asia-northeast1)へ自動でデプロイする。

| 種類 | 名前 | 値 |
|---|---|---|
| 環境変数 | `DB_USER` / `DB_NAME` | Cloud SQL のユーザーとデータベース |
| 環境変数 | `INSTANCE_UNIX_SOCKET` | `/cloudsql/<project>:<region>:<instance>` |
| 環境変数 | `GOOGLE_CLOUD_PROJECT` / `GOOGLE_CLOUD_LOCATION` | Gemini(Vertex AI)の呼び出し先 |
| 環境変数 | `ALLOWED_ORIGINS` | フロントエンドの URL(カンマ区切りで複数指定できる) |
| シークレット | `DB_PASSWORD` / `JWT_SECRET` | Secret Manager から渡す |

テーブルはサーバーの起動時に `backend/migrations/` から自動で作られる。

### フロントエンド(Vercel)

Root Directory を `frontend` にしてリポジトリを取り込み、環境変数 `VITE_API_BASE_URL` に
Cloud Run の URL を設定する。デプロイ後、その URL を Cloud Run の `ALLOWED_ORIGINS` に加える。

## 環境変数

既定値のままローカルで動く。変更する場合は `backend/.env.example` と
`frontend/.env.example` を参照。バックエンドは `.env` を自動では読み込まないので、
シェルで export するか Cloud Run の設定で渡す。
