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

http://localhost:5173 を開き、「API: ok」「DB: ok」と表示されれば疎通している。

## 環境変数

既定値のままローカルで動く。変更する場合は `backend/.env.example` と
`frontend/.env.example` を参照。バックエンドは `.env` を自動では読み込まないので、
シェルで export するか Cloud Run の設定で渡す。
