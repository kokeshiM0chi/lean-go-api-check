package authz

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

// このファイルは仕様の一部です（CODEOWNERS で保護する想定）。
//
// 仕様そのもの（機密性と完全性）は spec/AuthzGeneric.lean にあり、
// 第1回（lean-sample）の仕様 SpecDemo.Auth.AuthzSpec の一般形です。
// 下の法則は、それを go-lean が生成した型と ProcessDocumentRequest に当てはめたものです。

// Exposed はレスポンスでユーザに見えるドキュメントを返します。
//
// レスポンスの種類をすべて列挙しています。go-lean は enum の switch で
// 種類の列挙漏れをエラーにするので、Response に種類が増えたらここで必ず止まります。
//
//golean:verify confidentiality : AuthzGeneric.Confidentiality
//golean:verify+   (fun (d : Document) => d.«field:Owner») (fun (u : User) => u.«field:ID») Exposed
//golean:verify+   (fun db u req => ((ProcessDocumentRequest db u req).«field:Response», (ProcessDocumentRequest db u req).«field:DB»))
//golean:verify integrity : AuthzGeneric.Integrity
//golean:verify+   (fun (d : Document) => d.«field:Owner») (fun (u : User) => u.«field:ID»)
//golean:verify+   (fun db u req => ((ProcessDocumentRequest db u req).«field:Response», (ProcessDocumentRequest db u req).«field:DB»))
func Exposed(r Response) lean.List[Document] {
	switch v := r.Case().(type) {
	case Failure:
		return lean.Nil[Document]()
	case DocFound:
		return lean.Cons(v.Doc, lean.Nil[Document]())
	case DocList:
		return v.Docs
	case Updated:
		return lean.Nil[Document]()
	}
	return lean.Nil[Document]()
}
