package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/kokeshiM0chi/lean-go-api-check/authz"
)

// Account はログインできるユーザ（デモ用。パスワードは平文で持っている）。
type Account struct {
	User     authz.User
	Password string
}

// sessions はログイン中のトークンとユーザの対応（認証）。
type sessions struct {
	mu     sync.Mutex
	tokens map[string]authz.User
}

func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// login は POST /login。名前とパスワードを確かめてトークンを返す。
func (s *Server) login(c *gin.Context) {
	var in struct {
		Name     string `json:"name" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and password are required"})
		return
	}
	for _, a := range s.accounts {
		if a.User.Name == in.Name && subtle.ConstantTimeCompare([]byte(a.Password), []byte(in.Password)) == 1 {
			token := newToken()
			s.sessions.mu.Lock()
			s.sessions.tokens[token] = a.User
			s.sessions.mu.Unlock()
			c.JSON(http.StatusOK, gin.H{"token": token})
			return
		}
	}
	c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
}

// requireLogin は Authorization: Bearer <token> を確かめ、ログインユーザをコンテキストに入れる。
func (s *Server) requireLogin(c *gin.Context) {
	token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
	s.sessions.mu.Lock()
	u, found := s.sessions.tokens[token]
	s.sessions.mu.Unlock()
	if !ok || !found {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "login required"})
		return
	}
	c.Set("user", u)
	c.Next()
}

func currentUser(c *gin.Context) authz.User {
	return c.MustGet("user").(authz.User)
}
