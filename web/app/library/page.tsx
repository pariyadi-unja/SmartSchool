"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Book = { id: string; title: string; author: string | null; isbn: string | null; copies: number; on_loan: number };
type Loan = { id: string; book_title: string; nis: string; full_name: string; borrowed_at: string; due_date: string | null; returned_at: string | null };
type Student = { id: string; nis: string; full_name: string };

function LibraryPanel() {
  const books = useData<{ items: Book[] }>(() => api("/books"), "");
  const students = useData<{ items: Student[] }>(() => api("/students"), "");
  const [activeOnly, setActiveOnly] = useState(true);
  const loans = useData<{ items: Loan[] }>(
    () => api(`/book-loans?active=${activeOnly ? "1" : "0"}`),
    String(activeOnly),
  );

  const [bookForm, setBookForm] = useState({ title: "", author: "", isbn: "", copies: 1 });
  const [loanForm, setLoanForm] = useState({ book_id: "", student_id: "", due_date: "" });
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const addBook = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/books", { method: "POST", body: bookForm });
      setBookForm({ title: "", author: "", isbn: "", copies: 1 });
      setNotice({ kind: "ok", text: "Buku ditambahkan." });
      books.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const borrow = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/book-loans", { method: "POST", body: loanForm });
      setNotice({ kind: "ok", text: "Peminjaman dicatat." });
      setLoanForm({ ...loanForm, book_id: "", student_id: "" });
      loans.reload();
      books.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const returnBook = async (id: string) => {
    try {
      await api(`/book-loans/${id}/return`, { method: "PATCH", body: {} });
      loans.reload();
      books.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <>
      <Panel title={`Katalog buku${books.data ? ` (${books.data.items.length})` : ""}`}>
        {books.loading ? <p className="muted">Memuat…</p> : books.error ? <Notice kind="error">{books.error}</Notice> : (
          <table>
            <thead><tr><th>Judul</th><th>Pengarang</th><th>Tersedia</th><th>Dipinjam</th></tr></thead>
            <tbody>
              {books.data!.items.map((book) => (
                <tr key={book.id}>
                  <td>{book.title}</td><td className="muted">{book.author ?? "—"}</td>
                  <td>{book.copies > 0 ? <Badge kind="ok">{book.copies}</Badge> : <Badge kind="bad">habis</Badge>}</td>
                  <td>{book.on_loan}</td>
                </tr>
              ))}
              {books.data!.items.length === 0 ? <tr><td colSpan={4} className="muted">Belum ada buku.</td></tr> : null}
            </tbody>
          </table>
        )}
        <form onSubmit={addBook} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
          <Field label="Judul"><input value={bookForm.title} onChange={(e) => setBookForm({ ...bookForm, title: e.target.value })} required /></Field>
          <Field label="Pengarang"><input value={bookForm.author} onChange={(e) => setBookForm({ ...bookForm, author: e.target.value })} /></Field>
          <Field label="ISBN"><input value={bookForm.isbn} onChange={(e) => setBookForm({ ...bookForm, isbn: e.target.value })} /></Field>
          <Field label="Jumlah kopi"><input type="number" min={1} value={bookForm.copies} onChange={(e) => setBookForm({ ...bookForm, copies: Number(e.target.value) })} /></Field>
          <button className="btn" disabled={busy}>Tambah buku</button>
        </form>
      </Panel>

      <Panel title="Peminjaman">
        <div className="formGrid" style={{ marginBottom: "1rem" }}>
          <Field label="Tampilkan">
            <select value={activeOnly ? "1" : "0"} onChange={(e) => setActiveOnly(e.target.value === "1")}>
              <option value="1">Masih dipinjam</option>
              <option value="0">Semua riwayat</option>
            </select>
          </Field>
        </div>
        {loans.loading ? <p className="muted">Memuat…</p> : loans.error ? <Notice kind="error">{loans.error}</Notice> : (
          <table>
            <thead><tr><th>Buku</th><th>Siswa</th><th>Pinjam</th><th>Jatuh tempo</th><th>Status</th><th></th></tr></thead>
            <tbody>
              {loans.data!.items.map((loan) => (
                <tr key={loan.id}>
                  <td>{loan.book_title}</td>
                  <td>{loan.full_name}<br /><span className="muted">{loan.nis}</span></td>
                  <td>{loan.borrowed_at}</td>
                  <td>{loan.due_date ?? "—"}</td>
                  <td>{loan.returned_at ? <Badge kind="ok">kembali {loan.returned_at}</Badge> : <Badge kind="warn">dipinjam</Badge>}</td>
                  <td>{loan.returned_at ? null : <button className="btn small ghost" onClick={() => returnBook(loan.id)}>Kembalikan</button>}</td>
                </tr>
              ))}
              {loans.data!.items.length === 0 ? <tr><td colSpan={6} className="muted">Tidak ada peminjaman.</td></tr> : null}
            </tbody>
          </table>
        )}
        <form onSubmit={borrow} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
          <Field label="Buku">
            <select value={loanForm.book_id} onChange={(e) => setLoanForm({ ...loanForm, book_id: e.target.value })} required>
              <option value="">Pilih…</option>
              {(books.data?.items ?? []).filter((b) => b.copies > 0).map((book) => (
                <option key={book.id} value={book.id}>{book.title} ({book.copies})</option>
              ))}
            </select>
          </Field>
          <Field label="Siswa">
            <select value={loanForm.student_id} onChange={(e) => setLoanForm({ ...loanForm, student_id: e.target.value })} required>
              <option value="">Pilih…</option>
              {(students.data?.items ?? []).map((s) => (
                <option key={s.id} value={s.id}>{s.nis} · {s.full_name}</option>
              ))}
            </select>
          </Field>
          <Field label="Jatuh tempo"><input type="date" value={loanForm.due_date} onChange={(e) => setLoanForm({ ...loanForm, due_date: e.target.value })} /></Field>
          <button className="btn" disabled={busy}>Pinjamkan</button>
        </form>
        {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
      </Panel>
    </>
  );
}

export default function LibraryPage() {
  return (
    <RequireAuth>
      <Shell title="Perpustakaan" subtitle="Katalog buku dan peminjaman">
        <LibraryPanel />
      </Shell>
    </RequireAuth>
  );
}
