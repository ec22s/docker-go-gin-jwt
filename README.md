# docker-go-gin-jwt

Dockerで完結する、Go + Ginで公開鍵認証のJWT生成・検証をするツール的コンテナ

- リポジトリ https://github.com/ec22s/docker-go-gin-gorm からDBを外しJWT処理に特化したものです

- 最速でJWTを試すなら https://www.jwt.io の方が便利です ^^; 本リポジトリの目的はGinでのテンプレ作成と、ローカル環境 + CUI + ファイル編集で繰り返しテストを行うことです


- JWTのハッシュアルゴリズムは `RS512 (RSA-SHA256)` 、秘密鍵でJWT生成、公開鍵でJWT検証をします

- Ginの実装は https://qiita.com/fujifuji1414/items/b95d3f0d5f79d77360cb を参考にしました

- ホットリロードで開発するためAirを利用

- 各ソフトウェア・ライブラリのバージョンは基本 `latest`

- 連絡等は[プロフィール](https://github.com/ec22s)記載のe-mailへお願いします

<br>

## 動作確認環境 (2025年12月)

- macOS 15.6 (24G84)

- GNU bash, version 5.3.3(1)-release (x86_64-apple-darwin23.6.0)

- Docker version 29.0.0, build 3d4129b9ea

- Docker Compse version v2.40.3-desktop.1

- OpenSSL 3.6.0 1 Oct 2025 (Library: OpenSSL 3.6.0 1 Oct 2025)

<br>

## 使用前の準備

- 利用者各位で、生成するJWTのペイロードJSONファイル、`RSA-SHA512` の秘密鍵・公開鍵、ユーザリストJSONファイルを準備して下さい

  - ペイロードJSONのサンプル
    ```
    {
      "iss": "test",
      "iat": null,
      "exp": null,
      "user_name": "oredayo"
    }
    ```

    - `user_name` だけ必須です (ユーザリストと照合するため)

    - `iat` `exp` の `null` については次項「使い方」の後半に説明があります

  - ユーザリストJSONのサンプル
    ```
    [
      "hogehoge",
      "oredayo",
      "watashi desu"
    ]
    ```

  - OpenSSLによる秘密鍵・公開鍵作成コマンド例

    ```
    openssl genpkey -algorithm RSA -out private_key.pem
    openssl rsa -pubout -in private_key.pem -out public_key.pem
    ```

  - ペイロードJSONのファイル名を `payload_example.json` としてリポジトリのルートに置きます。また秘密鍵のファイル名を `private_key1.pem` として同じくルートに置きます。ファイル名・パスはMakefileのJWT生成コマンドが依存します

    ```
    test-generate:
      @(${api}/generate -F json=@payload_example.json -F pem=@private_key1.pem 2>/dev/null) && echo
    ```

  - 公開鍵をリポジトリの `/app/publickeys` へ置きます。ファイル名は問いません。置き場所は `/app/utils/token/token.go` が依存します

  - ユーザリストJSONのファイルをリポジトリの `app/data/usernames.json` として置きます。このパスは前項と同じく `/app/utils/token/token.go` が依存します

<br>

## 使い方

- カレントはリポジトリのルートでいいです

- `make up` を実行します

  - コンテナのビルドと起動が行われます

- APIの準備を少し待ちます

  - `make test-root` が `404 page not found` を返せば準備完了です

  - ホスト側ポートのデフォルトは `8008` です。他のサービスが使っていると起動失敗します。設定箇所は後の方「設定」にあります

- `make test-generate` を実行するとAPIへペイロードと秘密鍵を送信します。正常ならJWTが生成され以下のように返します

  ```
  HTTP/1.1 200 OK
  ...
  {"token": ... }
  ```

- 取得したトークンを `api/validate` に投げると鍵の検証とユーザ名の照合が行われます。例えばcurlコマンドでは

  ```
  $ curl http://localhost:8008/api/validate -X POST -H "Authorization: Bearer トークン"
  ```

  - 正常時のレスポンスは以下のようになります。

    ```
    {"payload":{ ペイロードJSONで設定した内容 },"valid":true}
    ```

  - ペイロードの属性 `iat` (Issued At) が `null` なら生成時のタイムスタンプになります。属性自体が無いか `null` 以外なら変更しません

  - ペイロードの属性 `exp` (Expiration time) が `null` なら生成時刻にトークン有効期限を足した値が入ります。属性自体が無いか `null` 以外なら変更しません。有効期限の設定箇所は後の方「設定」にあります

- トークンのコピペが面倒なので、生成と検証を一気に行うコマンドを用意しました。`make test-generate-and-validate` です。実行するとまず `make test-generate` でトークンを取得し、それを使って `api/validate` に投げます。レスポンスは前項と同じです

<br>

## 使い方の補足

- 普通はJWTを閉じた環境で生成し、APIを担う側に公開鍵やヘッダ・ペイロードの情報を渡して、JWTだけでセキュアなAPIアクセスを行います。秘密鍵をAPIへ渡すのは便宜上 (一つのコンテナで全て兼ねるため) でご注意下さい


- ユーザ名の照合は本来、DB等へクエリすると思います。その場合は `/app/utils/token/token.go` → `func validateUser` の改修で対応できます

- `/app` をホスト機→コンテナに同期するボリュームとしています。ホスト機でファイルを編集するとAirのホットリロードが走ります

- 初期状態では `/app` 下に `go.mod` `go.sum` を置かずリポジトリ管理から外しました。コンテナの初期起動時に作成されます

<br>

## 便利コマンド

- `make clear-restart` 全て破棄してやり直し

- `make logs` Airのログのリアルタイム表示

  - 正常な起動直後の様子が下記です

  - 途中の `building...` で少し時間がかかります

    ```
    go-1  |
    go-1  |   __    _   ___
    go-1  |  / /\  | | | |_)
    go-1  | /_/--\ |_| |_| \_ v1.63.4, built with Go go1.25.5
    go-1  |
    go-1  | watching .
    go-1  | watching controllers
    go-1  | watching libraries
    go-1  | watching middlewares
    go-1  | watching models
    go-1  | watching utils
    go-1  | watching utils/token
    go-1  | building...
    go-1  | running...
    go-1  |
    go-1  | (略)
    go-1  |
    go-1  | [GIN-debug] [WARNING] You trusted all proxies, this is NOT safe. We recommend you to set a value.
    go-1  | Please check https://github.com/gin-gonic/gin/blob/master/docs/doc.md#dont-trust-all-proxies for details.
    go-1  | [GIN-debug] Listening and serving HTTP on :80
    ```

  - リクエストを投げると処理がログに出ます (正常時はほぼ1行)

- `make test-root` APIサーバの稼動チェック

  - `404 page not found` が返れば正常

- その他若干のコマンドがMakefileにあります

<br>

## エラーが起きる例

- ペイロードJSONがない、JSON内に属性 `user_name` がない

- JWT生成時に秘密鍵を渡せていない、又は中身がおかしい

- 秘密鍵とペアの公開鍵がコンテナの `/app/publickeys/` にない、又は中身がおかしい

- ユーザリストがコンテナの `/app/data/usernames.json` として存在しない、又は中身がおかしい

- ペイロードJSONの `user_name` で設定したユーザ名がユーザリストに存在しない

- 正常系／異常系のテストは、上記の各ファイルを変更するだけでできます

<br>

## 設定

- 同じ項目で複数ある記述箇所はまとめたいですが、とりあえず

- トークン有効期間

  - `/app/.env` → `TOKEN_HOUR_LIFESPAN`

- Gin

  - コンテナ内の待ち受けポート番号は下記2箇所に記載

    - 初期値 `80`

    - `/app/main.go`

    - `/compose.yml`

  - ホスト側ポート番号は下記2箇所に記載

    - 初期値 `8008`

    - `/compose.yml`

    - `/Makefile` → `HOST_PORT`

<br>

## TODO

- ユーザリスト等のパスや諸設定の環境変数化

- コンテナ起動時、Airのbuildingが終わるまで待たせたい

<br>

以上
