package server

import "github.com/kokeshiM0chi/lean-go-api-check/authz"

// DemoAccounts はデモ用のユーザ（alice と bob）。
func DemoAccounts() []Account {
	return []Account{
		{User: authz.User{ID: 1, Name: "alice"}, Password: "alice-pass"},
		{User: authz.User{ID: 2, Name: "bob"}, Password: "bob-pass"},
	}
}

// DemoDocs はデモ用のドキュメント。1 と 2 は alice の、3 は bob のもの。
func DemoDocs() []authz.Document {
	return []authz.Document{
		{ID: 1, Owner: 1, Title: "alice の日記", Body: "今日は Lean を書いた"},
		{ID: 2, Owner: 1, Title: "alice のメモ", Body: "go-lean を試す"},
		{ID: 3, Owner: 2, Title: "bob の秘密", Body: "誰にも見せない"},
	}
}
