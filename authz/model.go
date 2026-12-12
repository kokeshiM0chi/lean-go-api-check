// Package authz はドキュメント管理 API の認可のコアです。
//
// go-lean が扱える Go のサブセットで書かれていて、Lean のモデル（authz.lean）に自動変換されます。
// DB は lean.List、見つからないかもしれない値は lean.Option、ループは lean.FoldList で表します。
// 普通の Go の型（slice など）との変換は server パッケージが行います。
//
//golean:generate:enum Request { GetDoc default, ListMyDocs, UpdateDoc, ListUserDocs }
//golean:generate:enum Response { Failure default, DocFound, DocList, Updated }
//golean:verify:import AuthzGeneric
package authz

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

type UserID int64
type DocID int64

// User は認証済みのログインユーザ。
type User struct {
	ID   UserID
	Name string
}

type Document struct {
	ID    DocID
	Owner UserID
	Title string
	Body  string
}

type ErrorCode uint8

const (
	NotFound ErrorCode = iota
	Forbidden
)

// GetDoc は GET /docs/:id
type GetDoc struct{ ID DocID }

// ListMyDocs は GET /me/docs
type ListMyDocs struct{}

// ListUserDocs は GET /users/:userId/docs（チーム機能のために追加）
type ListUserDocs struct{ Owner UserID }

// UpdateDoc は PUT /docs/:id
type UpdateDoc struct {
	ID   DocID
	Body string
}

type Failure struct{ Code ErrorCode }
type DocFound struct{ Doc Document }
type DocList struct{ Docs lean.List[Document] }
type Updated struct{}

// Result はレスポンスと、更新後の DB。
type Result struct {
	Response Response
	DB       lean.List[Document]
}
