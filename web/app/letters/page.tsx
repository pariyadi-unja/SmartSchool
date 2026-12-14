"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Letter = { id: string; direction: string; number: string; letter_date: string; subject: string; correspondent: string | null; summary: string | null };

function LettersPanel() {
  const [direction, setDirection] = useState("");
  const letters = useData<{ items: Letter[] }>(
    () => api(`/letters${direction ? `?direction=${direction}` : ""}`),
    direction,
  );
  const [form, setForm] = useState({ direction: "in", number: "", letter_date: todayISO(), subject: "", correspondent: "", summary: "" });
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/letters", { method: "POST", body: form });
      setForm({ ...form, number: "", subject: "", correspondent: "", summary: "" });
      setNotice({ kind: "ok", text: "Surat diarsipkan." });
      letters.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Panel title="Arsip surat">
        <div className="formGrid" style={{ marginBottom: "1rem" }}>
          <Field label="Arah">
            <select value={direction} onChange={(e) => setDirection(e.target.value)}>
              <option value="">Semua</option>
              <option value="in">Surat masuk</option>
              <option value="out">Surat keluar</option>
            </select>
          </Field>
        </div>
        {letters.loading ? <p className="muted">Memuat…</p> : letters.error ? <Notice kind="error">{letters.error}</Notice> : (
          <table>
            <thead><tr><th>Tanggal</th><th>Nomor</th><th>Arah</th><th>Perihal</th><th>Koresponden</th><th>Ringkasan</th></tr></thead>
            <tbody>
              {letters.data!.items.map((letter) => (
                <tr key={letter.id}>
                  <td>{letter.letter_date}</td>
                  <td className="muted">{letter.number}</td>
                  <td><Badge kind={letter.direction === "in" ? "info" : "ok"}>{letter.direction === "in" ? "masuk" : "keluar"}</Badge></td>
                  <td>{letter.subject}</td>
                  <td>{letter.correspondent ?? "—"}</td>
                  <td className="muted" style={{ maxWidth: 280 }}>{letter.summary ?? "—"}</td>
                </tr>
              ))}
              {letters.data!.items.length === 0 ? <tr><td colSpan={6} className="muted">Belum ada surat.</td></tr> : null}
            </tbody>
          </table>
        )}
      </Panel>

      <Panel title="Arsipkan surat">
        <form onSubmit={create} className="formGrid">
          <Field label="Arah">
            <select value={form.direction} onChange={(e) => setForm({ ...form, direction: e.target.value })}>
              <option value="in">Masuk</option><option value="out">Keluar</option>
            </select>
          </Field>
          <Field label="Nomor surat"><input value={form.number} onChange={(e) => setForm({ ...form, number: e.target.value })} required /></Field>
          <Field label="Tanggal"><input type="date" value={form.letter_date} onChange={(e) => setForm({ ...form, letter_date: e.target.value })} required /></Field>
          <Field label="Perihal"><input value={form.subject} onChange={(e) => setForm({ ...form, subject: e.target.value })} required /></Field>
          <Field label="Koresponden"><input value={form.correspondent} onChange={(e) => setForm({ ...form, correspondent: e.target.value })} /></Field>
          <Field label="Ringkasan"><input value={form.summary} onChange={(e) => setForm({ ...form, summary: e.target.value })} /></Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Arsipkan"}</button>
        </form>
        {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
      </Panel>
    </>
  );
}

export default function LettersPage() {
  return (
    <RequireAuth>
      <Shell title="Surat & Arsip" subtitle="Surat masuk/keluar — arsip digital">
        <LettersPanel />
      </Shell>
    </RequireAuth>
  );
}
