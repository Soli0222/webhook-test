# webhook-test

Webhook の受信をログに出す Go HTTP サーバーです。`POST /` は受信確認、`GET /healthz` は稼働確認に使えます。本文は 1 MiB まで受け付け、それ以上は HTTP 413 を返します。ログには本文のバイト数とヘッダー名だけを記録し、ヘッダーの値や本文は出力しません。受信の認証は行わないため、QA にはダミーデータだけを使い、信頼できる環境で実行してください。

Helm chart を使う場合は、`image.tag` にログ秘匿化と本文の上限を含む公開済みイメージのタグを指定してください。

## ローカル QA

リポジトリルートで `go.mod` の Go と golangci-lint v2.16.0 を使います。

```sh
go mod tidy -diff
golangci-lint run
go test -race ./...
```

テストはサーバーを待ち受けさせず、外部認証なしでヘルスチェックと webhook の成功・拒否を検証します。Docker があれば `docker build --tag webhook-test:ci .` でイメージを公開せずにビルドできます。任意で `lefthook install` を実行するとコミット前に lint を実行します。手動では `lefthook run pre-commit --all-files` を使えます。
