# URL Shortener

Goで開発した、ユーザー認証機能付きのURL短縮サービスです。

要件整理・API/DB設計から、バックエンド実装、テスト、AWSへのデプロイ、実環境での動作確認までを一通り行うことを目的とした個人開発プロジェクトです。

> **公開状況:** AWS環境で結合テストを実施済みです。学習環境のリソースは削除予定（削除後は本番APIを利用できません）。

## 主な機能

- ユーザー登録（パスワードはハッシュ化して保存）
- セッションCookieを用いたログイン認証
- 認証済みユーザーによる短縮URLの作成
- ユーザー自身が登録したURLの一覧取得
- 短縮コードから元URLへのHTTP 302リダイレクト（認証不要）

## 技術スタック

| 分類 | 使用技術 |
| --- | --- |
| 言語 | Go |
| HTTPサーバー | `net/http` (`http.ServeMux`) |
| データベース | PostgreSQL / Amazon RDS for PostgreSQL |
| DBアクセス | `database/sql`, sqlc |
| DBマイグレーション | goose |
| 認証 | Cookie + PostgreSQLに保存するセッション |
| AWS | API Gateway (HTTP API), Lambda, Lambda Web Adapter, VPC, RDS, CloudWatch Logs |
| バージョン管理 | Git / GitHub |

## アーキテクチャ

```text
Client (curl / browser)
         |
         v
Amazon API Gateway (HTTP API)
         |   $default / GET /health
         v
AWS Lambda + Lambda Web Adapter
         |
         v
Go net/http (ServeMux)
         |
         v
Handler / Authentication Middleware
         |
         v
Service (business logic)
         |
         v
Repository (sqlc / database/sql)
         |
         v
Amazon RDS for PostgreSQL
```

- 5つのAPIを1つのLambda関数に集約しつつ、Goアプリケーション内部は**Handler / Service / Repository**に分離しました。
- LambdaからRDSへの通信にはVPC内のプライベートネットワークを使用しました。
- RDSはパブリックアクセスを無効にして構築しました。
- API GatewayとLambda Web Adapterを組み合わせ、既存の`net/http`アプリケーションを活用しました。
- `GET /health`を起動確認用に用意しました。

## API一覧

| Method | Endpoint | 認証 | 成功時のステータス | 内容 |
| --- | --- | --- | --- | --- |
| POST | `/users` | 不要 | `201 Created` | ユーザー登録 |
| POST | `/sessions` | 不要 | `201 Created` | ログイン、`session_id` Cookie発行 |
| POST | `/urls` | 必要 | `201 Created` | 短縮URL作成 |
| GET | `/urls` | 必要 | `200 OK` | 登録したURLの一覧取得 |
| GET | `/{short_code}` | 不要 | `302 Found` | 元URLへリダイレクト |
| GET | `/health` | 不要 | `200 OK` | ヘルスチェック |

### APIリクエスト例

以下の例では、ローカル環境で `localhost:8080` にHTTPサーバーを起動しているものとします。

**1. ユーザー登録**

```bash
curl -i -X POST 'http://localhost:8080/users' \
  -H 'Content-Type: application/json' \
  -d '{"username":"example_user","password":"ExamplePass123"}'
```

**2. ログイン（Cookieを保存）**

```bash
curl -i -c cookies.txt -X POST 'http://localhost:8080/sessions' \
  -H 'Content-Type: application/json' \
  -d '{"username":"example_user","password":"ExamplePass123"}'
```

**3. 短縮URL作成**

```bash
curl -i -b cookies.txt -X POST 'http://localhost:8080/urls' \
  -H 'Content-Type: application/json' \
  -d '{"original_url":"https://www.google.com","memo":"動作確認"}'
```

**4. URL一覧取得**

```bash
curl -i -b cookies.txt 'http://localhost:8080/urls'
```

**5. 元URLへのリダイレクト**

```bash
curl -i 'http://localhost:8080/<取得した6文字のshort_code>'
```

※ ログイン時に作成する`cookies.txt`にはセッション情報が入るため、Gitにはコミットしないでください。

## データベース設計

| テーブル | 役割 |
| --- | --- |
| `users` | ユーザーID、ユーザー名、パスワードハッシュなどを管理 |
| `sessions` | セッションID、ユーザーID、有効期限を管理 |
| `urls` | 元URL、短縮コード、ユーザーID、メモなどを管理 |

`users`と`sessions`、`users`と`urls`はそれぞれ1対多の関係です。`urls.short_code`は一意で、同一ユーザーによる同一URLの重複登録も制限しています。

## ローカルでの起動

事前にGoとPostgreSQLを用意し、マイグレーションによって必要なテーブルを作成します。

環境変数として、少なくとも以下を指定します。

| 環境変数 | 用途 | ローカル設定例 |
| --- | --- | --- |
| `DB_URL` | PostgreSQLへの接続文字列 | `postgres://user:password@localhost:5432/url_shortener?sslmode=disable` |
| `BASE_URL` | 短縮URLを生成する際のベースURL | `http://localhost:8080` |
| `PORT` | ローカルHTTPサーバーのポート | `8080` |

上記は**設定例**です。実際のDBユーザー名・パスワード・DB名に合わせて変更してください。認証情報をGitにコミットしないでください。

```bash
go run .
```

ヘルスチェック:

```bash
curl -i 'http://localhost:8080/health'
```

テスト実行:

```bash
go test ./...
```

## AWS環境での動作確認

2026年12月6日、API Gateway → Lambda → Goアプリケーション → RDSの構成で、以下のテストを実施しました。

| テスト内容 | 結果 |
| --- | --- |
| ユーザー登録 | `201 Created` |
| ログイン・セッションCookie発行 | `201 Created` |
| 短縮URL作成 | 正常に作成 |
| 登録URLの一覧取得 | `200 OK` |
| 短縮コードからのリダイレクト | `302 Found` / `Location`ヘッダー確認 |
| 存在しない短縮コード | `404 Not Found` |
| 未認証でのURL一覧取得 | `401 Unauthorized` |
| ユーザー名重複 | `409 Conflict` |
| 必須項目不足 | `400 Bad Request` |
| パスワード不一致 | `401 Unauthorized` / セッションCookie未発行 |

## 学習・設計上のポイント

- Go標準ライブラリを利用したHTTP APIの実装
- リクエストバリデーション・HTTPステータス・エラーハンドリング
- CookieとDB保存セッションによる認証・認可
- `database/sql`、sqlc、gooseを用いたPostgreSQLとの連携
- Handler / Service / Repositoryの責務分離
- ユニットテストとクラウド環境での結合テスト
- API Gateway・Lambda・VPC・RDSの接続とネットワーク設計

## 現時点での制約と今後の改善候補

- 学習用の最小構成であり、一般公開サービスとしての運用は想定していません。
- AWS環境で確認したセッションCookieには`Secure`属性が設定されていません。HTTPSで継続公開する場合は修正が必要です。
- Terraformによるインフラのコード化、CI/CDパイプライン、Docker化は今回の実装対象外です。
- クラウド環境は学習終了後に削除するため、公開APIの常時稼働は保証しません。

## リポジトリ

Source: https://github.com/hiroki-pixel/url-shortener
