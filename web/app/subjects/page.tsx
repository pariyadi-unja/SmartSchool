"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Subject = { id: string; code: string; name: string };

function SubjectsPanel() {
  const { data, loading, error, reload } = useData<{ items: Subject[] }>(() => api("/subjects"), "");
  const [form, setForm] = useState({ code: "", name: "" });
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/subjects", { method: "POST", body: form });
      setForm({ code: "", name: "" });
      setStatus({ kind: "ok", text: "Mapel ditambahkan." });
      reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Panel title={`Mata Pelajaran${data ? ` (${data.items.length})` : ""}`}>
      {loading ? <p className="muted">Memuat…</p> : error ? <Notice kind="error">{error}</Notice> : (
        <table>
          <thead><tr><th>Kode</th><th>Nama</th></tr></thead>
          <tbody>
            {data!.items.map((subject) => (
              <tr key={subject.id}><td>{subject.code}</td><td>{subject.name}</td></tr>
            ))}
            {data!.items.length === 0 ? <tr><td colSpan={2} className="muted">Belum ada mapel.</td></tr> : null}
          </tbody>
        </table>
      )}

      <form onSubmit={create} className="formGrid" style={{ marginTop: "1.2rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
        <Field label="Kode"><input value={form.code} onChange={(e) => setForm({ ...form, code: e.target.value })} required /></Field>
        <Field label="Nama mapel"><input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required /></Field>
        <button className="btn" disabled={busy}>{busy ? "…" : "Tambah mapel"}</button>
      </form>
      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </Panel>
  );
}

export default function SubjectsPage() {
  return (
    <RequireAuth>
      <Shell title="Mata Pelajaran" subtitle="Master data kurikulum">
        <SubjectsPanel />
      </Shell>
    </RequireAuth>
  );
}
