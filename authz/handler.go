package authz

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

// ---- findDoc: ID が一致する最初のドキュメント ----

type findState struct {
	ID    DocID
	Found lean.Option[Document]
}

func findStep(d Document, s findState) lean.FoldControl[findState] {
	if d.ID == s.ID {
		return lean.FoldControl[findState]{State: findState{ID: s.ID, Found: lean.Some(d)}, Stop: true}
	}
	return lean.FoldControl[findState]{State: s, Stop: false}
}

func findDoc(db lean.List[Document], id DocID) lean.Option[Document] {
	return lean.FoldListUntil(db, findState{ID: id, Found: lean.None[Document]()}, findStep).State.Found
}

// ---- reverse: リストを逆順にする（Cons で積むと逆順になるため） ----

func consStep(d Document, acc lean.List[Document]) lean.List[Document] {
	return lean.Cons(d, acc)
}

func reverse(l lean.List[Document]) lean.List[Document] {
	return lean.FoldList(l, lean.Nil[Document](), consStep)
}

// ---- listDocsOf: 指定した所有者のドキュメントを集める ----

type ownedState struct {
	Owner UserID
	Out   lean.List[Document]
}

func ownedStep(d Document, s ownedState) ownedState {
	if d.Owner == s.Owner {
		return ownedState{Owner: s.Owner, Out: lean.Cons(d, s.Out)}
	}
	return s
}

func listDocsOf(db lean.List[Document], owner UserID) lean.List[Document] {
	return reverse(lean.FoldList(db, ownedState{Owner: owner, Out: lean.Nil[Document]()}, ownedStep).Out)
}

// ---- updateBody: 指定 ID の、指定した所有者のドキュメントだけ本文を書き換える ----

type updateState struct {
	ID    DocID
	Owner UserID
	Body  string
	Out   lean.List[Document]
}

func updateStep(d Document, s updateState) updateState {
	// ID が同じでも、自分のドキュメントだけを書き換える
	if d.ID == s.ID && d.Owner == s.Owner {
		next := Document{ID: d.ID, Owner: d.Owner, Title: d.Title, Body: s.Body}
		return updateState{ID: s.ID, Owner: s.Owner, Body: s.Body, Out: lean.Cons(next, s.Out)}
	}
	return updateState{ID: s.ID, Owner: s.Owner, Body: s.Body, Out: lean.Cons(d, s.Out)}
}

func updateBody(db lean.List[Document], owner UserID, id DocID, body string) lean.List[Document] {
	initial := updateState{ID: id, Owner: owner, Body: body, Out: lean.Nil[Document]()}
	return reverse(lean.FoldList(db, initial, updateStep).Out)
}

// ---- ProcessDocumentRequest: ドキュメント API のリクエストを、認可したうえで処理する ----

func failure(code ErrorCode, db lean.List[Document]) Result {
	return Result{Response: NewResponseFailure(Failure{Code: code}), DB: db}
}

// ProcessDocumentRequest は認証済みのユーザ u からのリクエストを処理し、レスポンスと更新後の DB を返す。
func ProcessDocumentRequest(db lean.List[Document], u User, req Request) Result {
	switch r := req.Case().(type) {
	case GetDoc:
		found := findDoc(db, r.ID)
		if !found.IsSome() {
			return failure(NotFound, db)
		}
		d := found.UnwrapOr(Document{ID: 0, Owner: 0, Title: "", Body: ""})
		if d.Owner != u.ID {
			return failure(Forbidden, db)
		}
		return Result{Response: NewResponseDocFound(DocFound{Doc: d}), DB: db}
	case ListMyDocs:
		return Result{Response: NewResponseDocList(DocList{Docs: listDocsOf(db, u.ID)}), DB: db}
	case ListUserDocs:
		return Result{Response: NewResponseDocList(DocList{Docs: listDocsOf(db, r.Owner)}), DB: db}
	case UpdateDoc:
		found := findDoc(db, r.ID)
		if !found.IsSome() {
			return failure(NotFound, db)
		}
		d := found.UnwrapOr(Document{ID: 0, Owner: 0, Title: "", Body: ""})
		if d.Owner != u.ID {
			return failure(Forbidden, db)
		}
		return Result{Response: NewResponseUpdated(Updated{}), DB: updateBody(db, u.ID, r.ID, r.Body)}
	}
	return failure(NotFound, db)
}
