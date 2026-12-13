import «authz».«authz»

/-!
# 証明: go-lean が Go から生成した ProcessDocumentRequest が、認可の仕様を満たすこと

ループ（`lean.FoldList`）は Lean では `List.foldl` になります。
各ループについて「何が保たれるか」を補題として示し、最後に `ProcessDocumentRequest` の場合分けで仕様を示します。
-/
namespace GoLean.«github.com/kokeshiM0chi/lean-go-api-check/authz».Proofs

open GoLean.«github.com/kokeshiM0chi/lean-go-api-check/authz»

/-- `reverse`（Cons で積み直す）はリストの逆順 -/
theorem reverse_eq (l : List Document) : «reverse» l = l.reverse := by
  have h : ∀ acc : List Document,
      List.foldl (fun s i => «consStep» i s) acc l = l.reverse ++ acc := by
    induction l with
    | nil => intro acc; simp
    | cons x xs _ => intro acc; simp [List.foldl, «consStep»]
  simpa [«reverse», «fold».list] using h []

/-- `ownedStep` の 1 ステップ: 所有者が一致すれば Out に積む -/
theorem ownedStep_eq (x : Document) (s : «ownedState») :
    «ownedStep» x s = if x.«field:Owner» = s.«field:Owner» then
      { s with «field:Out» := x :: s.«field:Out» } else s := by
  by_cases h : x.«field:Owner» = s.«field:Owner» <;> simp [«ownedStep», h]

/-- `updateStep` の 1 ステップ: 自分のものなら本文を書き換え、どちらにせよ Out に積む -/
theorem updateStep_eq (x : Document) (s : «updateState») :
    «updateStep» x s = { s with «field:Out» :=
      (if x.«field:ID» = s.«field:ID» ∧ x.«field:Owner» = s.«field:Owner» then
        { x with «field:Body» := s.«field:Body» } else x) :: s.«field:Out» } := by
  by_cases h1 : x.«field:ID» = s.«field:ID» <;>
    by_cases h2 : x.«field:Owner» = s.«field:Owner» <;> simp [«updateStep», h1, h2]

/-- `ownedStep` のループは `filter`（逆順に積まれる） -/
@[simp] theorem owned_out (l : List Document) (s : «ownedState») :
    (l.foldl (fun s i => «ownedStep» i s) s).«field:Out»
      = (l.filter (fun x => decide (x.«field:Owner» = s.«field:Owner»))).reverse ++ s.«field:Out» := by
  induction l generalizing s with
  | nil => simp
  | cons x xs ih =>
    simp only [List.foldl]; rw [ih, ownedStep_eq]
    by_cases hx : x.«field:Owner» = s.«field:Owner» <;> simp [hx, List.filter]

/-- `updateStep` のループは `map`（逆順に積まれる） -/
@[simp] theorem update_out (l : List Document) (s : «updateState») :
    (l.foldl (fun s i => «updateStep» i s) s).«field:Out»
      = (l.map fun x => if x.«field:ID» = s.«field:ID» ∧ x.«field:Owner» = s.«field:Owner» then
          { x with «field:Body» := s.«field:Body» } else x).reverse ++ s.«field:Out» := by
  induction l generalizing s with
  | nil => simp
  | cons x xs ih =>
    simp only [List.foldl]; rw [ih, updateStep_eq]; simp

/-- 証明で展開する定義（ProcessDocumentRequest から呼ばれる関数） -/
macro "unfold_handle" : tactic => `(tactic|
  simp only [«ProcessDocumentRequest», «failure», «listDocsOf», «updateBody», reverse_eq, «fold».list,
    owned_out, update_out, List.reverse_append, List.reverse_reverse, List.reverse_nil,
    List.nil_append, List.append_nil] at *)

theorem «confidentiality» : Laws.«confidentiality» := by
  intro db u req d hd
  cases req <;> unfold_handle <;> (repeat' split at hd) <;> simp_all [«Exposed»]

theorem «integrity» : Laws.«integrity» := by
  intro db u req d hd hne
  cases req <;> unfold_handle <;> (repeat' split) <;> simp_all
  all_goals exact ⟨d, hd, by simp [hne]⟩

end GoLean.«github.com/kokeshiM0chi/lean-go-api-check/authz».Proofs
