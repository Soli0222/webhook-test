# webhook-test

Webhook の受信内容をログに出す Go HTTP サーバーです。`POST /` は受信確認、`GET /healthz` は稼働確認に使えます。ヘッダーと本文を記録するため、QA にはダミーデータだけを使ってください。

## ローカル QA

リポジトリルートで `go.mod` の Go と golangci-lint v2.16.0 を使います。

```sh
go mod tidy -diff
golangci-lint run
go test -race ./...
```

テストはサーバーを待ち受けさせず、外部認証なしでヘルスチェックと webhook の成功・拒否を検証します。Docker があれば `docker build --tag webhook-test:ci .` でイメージを公開せずにビルドできます。任意で `lefthook install` を実行するとコミット前に lint を実行します。手動では `lefthook run pre-commit --all-files` を使えます。
