"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Teacher = { id: string; nip: string | null; full_name: string; status: string };

function TeachersPanel() {
  const { data, loading, error, reload } = useData<{ items: Teacher[] }>(() => api("/teachers"), "");
  const [form, setForm] = useState({ nip: "", nuptk: "", full_name: "" });
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/teachers", { method: "POST", body: form });
      setForm({ nip: "", nuptk: "", full_name: "" });
      setStatus({ kind: "ok", text: "Guru ditambahkan." });
      reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Panel title={`Guru${data ? ` (${data.items.length})` : ""}`}>
      {loading ? <p className="muted">Memuat…</p> : error ? <Notice kind="error">{error}</Notice> : (
        <table>
          <thead><tr><th>NIP</th><th>Nama</th><th>Status</th></tr></thead>
          <tbody>
            {data!.items.map((teacher) => (
              <tr key={teacher.id}><td>{teacher.nip ?? "—"}</td><td>{teacher.full_name}</td><td>{teacher.status}</td></tr>
            ))}
            {data!.items.length === 0 ? <tr><td colSpan={3} className="muted">Belum ada guru.</td></tr> : null}
          </tbody>
        </table>
      )}

      <form onSubmit={create} className="formGrid" style={{ marginTop: "1.2rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
        <Field label="NIP (opsional)"><input value={form.nip} onChange={(e) => setForm({ ...form, nip: e.target.value })} /></Field>
        <Field label="NUPTK (opsional)"><input value={form.nuptk} onChange={(e) => setForm({ ...form, nuptk: e.target.value })} /></Field>
        <Field label="Nama lengkap"><input value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} required /></Field>
        <button className="btn" disabled={busy}>{busy ? "…" : "Tambah guru"}</button>
      </form>
      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </Panel>
  );
}

export default function TeachersPage() {
  return (
    <RequireAuth>
      <Shell title="Guru" subtitle="Master data pendidik">
        <TeachersPanel />
      </Shell>
    </RequireAuth>
  );
}
