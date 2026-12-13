// Package store はインメモリの DB です。
//
// DB はこのパッケージの外から直接は触れません。読み書きは必ず Do を通り、
// Do は検証済みの authz.ProcessDocumentRequest だけを呼びます。HTTP 層に認可ロジックを書けない構造にしています。
package store

import (
	"sync"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/kokeshiM0chi/lean-go-api-check/authz"
)

type Store struct {
	mu sync.Mutex
	db lean.List[authz.Document]
}

// New は docs を初期データとして持つ Store を作ります。
func New(docs []authz.Document) *Store {
	db := lean.Nil[authz.Document]()
	for i := len(docs) - 1; i >= 0; i-- {
		db = lean.Cons(docs[i], db)
	}
	return &Store{db: db}
}

// Do は認証済みのユーザ u のリクエストを authz.ProcessDocumentRequest で処理し、DB を更新します。
func (s *Store) Do(u authz.User, req authz.Request) authz.Response {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := authz.ProcessDocumentRequest(s.db, u, req)
	s.db = result.DB
	return result.Response
}
