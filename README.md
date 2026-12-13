# lean-go-api-check: Go の API の認可を Lean で検査する

[go-lean](https://github.com/kokeshiM0chi/go-lean) で Go のコードを Lean に変換し、
「ログインユーザは自分のドキュメントにしか触れない」という仕様を証明するデモです。
仕様は第1回の [lean-sample](https://github.com/kokeshiM0chi/lean-sample)（サブモジュール）のものを使います。

| パス | 内容 |
| --- | --- |
| `authz/` | 認可のコア（go-lean の対応範囲の Go）。`authz.lean` は go-lean が生成した Lean モデル、`authz_proofs.lean` が証明 |
| `authz/spec.go` | 仕様の法則（`//golean:verify`）と、レスポンスで見えるドキュメント `Exposed` |
| `spec/AuthzGeneric.lean` | 認可の仕様の一般形。第1回の仕様と定義上同じであることを示している |
| `internal/store/` | インメモリ DB。読み書きは必ず検証済みの `authz.ProcessDocumentRequest` を通る |
| `server/` | HTTP の API（ログイン、HTTP と authz の型の変換） |
| `third_party/lean-sample/` | 第1回のリポジトリ（サブモジュール） |

## 実行

```sh
git clone --recurse-submodules https://github.com/kokeshiM0chi/lean-go-api-check.git
cd lean-go-api-check
go tool go-lean verify ./authz   # 仕様の証明
go test ./...                    # HTTP のテスト
go run ./cmd/server              # :8080 で起動
```

```sh
TOKEN=$(curl -s -X POST localhost:8080/login -d '{"name":"alice","password":"alice-pass"}' | jq -r .token)
curl -s localhost:8080/me/docs -H "Authorization: Bearer $TOKEN"
curl -s localhost:8080/docs/3  -H "Authorization: Bearer $TOKEN"   # bob の文書 → 403
```

## PR を想定したブランチ

| ブランチ | 内容 | 結果 |
| --- | --- | --- |
| `pr/list-user-docs` | `GET /users/:userId/docs` を追加（本人確認なし） | ❌ 機密性違反（IDOR） |
| `pr/update-trust-request-owner` | 更新時にリクエストボディの `owner` を信用 | ❌ 完全性違反（mass assignment） |
| `pr/get-hide-existence` | 他人のドキュメントに 403 ではなく 404 を返す（存在を隠す） | ✅ 仕様を満たす |
