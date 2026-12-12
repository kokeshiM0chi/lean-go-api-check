// Package server は Gin で書いたドキュメント管理 API です。
//
// ここでは認証（ログイン）と、HTTP と authz の型の変換だけを行います。
// 「誰がどのドキュメントに触れてよいか」という認可は、Lean で検証済みの authz.ProcessDocumentRequest が決めます。
package server

import (
	"net/http"
	"strconv"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/gin-gonic/gin"
	"github.com/kokeshiM0chi/lean-go-api-check/authz"
	"github.com/kokeshiM0chi/lean-go-api-check/internal/store"
)

type Server struct {
	store    *store.Store
	accounts []Account
	sessions sessions
}

// New は API のルーティングを組み立てます。
func New(st *store.Store, accounts []Account) *gin.Engine {
	s := &Server{store: st, accounts: accounts, sessions: sessions{tokens: map[string]authz.User{}}}
	r := gin.New()
	r.Use(gin.Recovery())
	r.POST("/login", s.login)
	api := r.Group("/", s.requireLogin)
	api.GET("/docs/:id", s.getDoc)
	api.GET("/me/docs", s.listMyDocs)
	api.PUT("/docs/:id", s.updateDoc)
	api.GET("/users/:userId/docs", s.listUserDocs)
	return r
}

type docJSON struct {
	ID    int64  `json:"id"`
	Owner int64  `json:"owner"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

func toJSON(d authz.Document) docJSON {
	return docJSON{ID: int64(d.ID), Owner: int64(d.Owner), Title: d.Title, Body: d.Body}
}

func appendDoc(d authz.Document, acc []docJSON) []docJSON { return append(acc, toJSON(d)) }

func docID(c *gin.Context) (authz.DocID, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}
	return authz.DocID(id), true
}

// render は authz のレスポンスを HTTP のレスポンスに変換します。
func render(c *gin.Context, resp authz.Response) {
	switch r := resp.Case().(type) {
	case authz.Failure:
		if r.Code == authz.Forbidden {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		}
	case authz.DocFound:
		c.JSON(http.StatusOK, toJSON(r.Doc))
	case authz.DocList:
		c.JSON(http.StatusOK, gin.H{"docs": lean.FoldList(r.Docs, []docJSON{}, appendDoc)})
	case authz.Updated:
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

// getDoc は GET /docs/:id
func (s *Server) getDoc(c *gin.Context) {
	id, ok := docID(c)
	if !ok {
		return
	}
	render(c, s.store.Do(currentUser(c), authz.NewRequestGetDoc(authz.GetDoc{ID: id})))
}

// listMyDocs は GET /me/docs
func (s *Server) listMyDocs(c *gin.Context) {
	render(c, s.store.Do(currentUser(c), authz.NewRequestListMyDocs(authz.ListMyDocs{})))
}

// updateDoc は PUT /docs/:id
func (s *Server) updateDoc(c *gin.Context) {
	id, ok := docID(c)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	render(c, s.store.Do(currentUser(c), authz.NewRequestUpdateDoc(authz.UpdateDoc{ID: id, Body: in.Body})))
}

// listUserDocs は GET /users/:userId/docs
func (s *Server) listUserDocs(c *gin.Context) {
	owner, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	render(c, s.store.Do(currentUser(c), authz.NewRequestListUserDocs(authz.ListUserDocs{Owner: authz.UserID(owner)})))
}
