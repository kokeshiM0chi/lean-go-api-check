import SpecDemo.Auth.Spec

/-!
# 認可の仕様（一般形）

第1回（lean-sample）の仕様 `SpecDemo.Auth.AuthzSpec` は、第1回の Lean の型に固定されています。
ここでは同じ仕様を、ドキュメント・ユーザ・リクエスト・レスポンスの型を引数にとる形で書き直します。
go-lean が Go から生成した型にも、この一般形をそのまま当てはめられます。

末尾の定理で、第1回の仕様がこの一般形の特殊化と **定義上同じ** であることを確かめています。
-/
namespace AuthzGeneric

variable {Doc User Req Resp Uid : Type}

/-- 機密性: レスポンスに含まれるドキュメントはすべて、リクエストしたユーザのもの -/
def Confidentiality (owner : Doc → Uid) (uid : User → Uid) (exposed : Resp → List Doc)
    (handle : List Doc → User → Req → Resp × List Doc) : Prop :=
  ∀ db u req, ∀ d ∈ exposed (handle db u req).1, owner d = uid u

/-- 完全性: 他人のドキュメントは、変更も削除もされずに DB に残る -/
def Integrity (owner : Doc → Uid) (uid : User → Uid)
    (handle : List Doc → User → Req → Resp × List Doc) : Prop :=
  ∀ db u req, ∀ d ∈ db, owner d ≠ uid u → d ∈ (handle db u req).2

open SpecDemo.Auth in
/-- 第1回の機密性は、一般形を第1回の型に当てはめたもの -/
theorem confidentiality_eq (h : Handler) :
    SpecDemo.Auth.Confidentiality h = Confidentiality SpecDemo.Auth.Document.owner SpecDemo.Auth.User.id SpecDemo.Auth.Response.exposed h := rfl

open SpecDemo.Auth in
/-- 第1回の完全性は、一般形を第1回の型に当てはめたもの -/
theorem integrity_eq (h : Handler) :
    SpecDemo.Auth.Integrity h = Integrity SpecDemo.Auth.Document.owner SpecDemo.Auth.User.id h := rfl

end AuthzGeneric
