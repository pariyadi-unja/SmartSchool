"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Student = { nisn: string | null;
  id: string;
  nis: string;
  full_name: string;
  gender: string | null;
  birth_date: string | null;
  status: string;
};

function StudentsPanel() {
  const [search, setSearch] = useState("");
  const { data, loading, error, reload } = useData<{ items: Student[]; total: number }>(
    () => api(`/students?search=${encodeURIComponent(search)}`),
    search,
  );

  const [form, setForm] = useState({ nis: "", nisn: "", full_name: "", gender: "", birth_date: "" });
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const [csvBusy, setCsvBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/students", { method: "POST", body: form });
      setForm({ nis: "", nisn: "", full_name: "", gender: "", birth_date: "" });
      setStatus({ kind: "ok", text: "Siswa ditambahkan." });
      reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const importCsv = async (file: File) => {
    setCsvBusy(true);
    setStatus(null);
    try {
      const text = await file.text();
      const result = await api<{ created: number; skipped: number; errors: { line: number; reason: string }[] }>(
        "/students/import",
        { method: "POST", body: text, contentType: "text/csv" },
      );
      const parts = [`${result.created} siswa diimpor`, `${result.skipped} dilewati (NIS sudah ada)`];
      if (result.errors.length > 0) parts.push(`${result.errors.length} baris gagal: ${result.errors.map((e) => `baris ${e.line}`).join(", ")}`);
      setStatus({ kind: result.errors.length > 0 ? "error" : "ok", text: parts.join(" · ") });
      reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setCsvBusy(false);
    }
  };

  return (
    <Panel title={`Siswa${data ? ` (${data.total})` : ""}`}>
      <div style={{ display: "flex", gap: "0.6rem", marginBottom: "1rem", flexWrap: "wrap", alignItems: "end" }}>
        <div style={{ flex: 1, minWidth: 200 }}>
          <Field label="Cari nama / NIS">
            <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="mis. Ahmad" />
          </Field>
        </div>
        <label className="btn ghost" style={{ display: "inline-block" }}>
          {csvBusy ? "Mengimpor…" : "Impor CSV"}
          <input
            type="file"
            accept=".csv,text/csv"
            style={{ display: "none" }}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) importCsv(file);
              e.target.value = "";
            }}
          />
        </label>
      </div>

      {loading ? <p className="muted">Memuat…</p> : error ? <Notice kind="error">{error}</Notice> : (
        <table>
          <thead>
            <tr><th>NIS</th><th>Nama</th><th>L/P</th><th>Lahir</th><th>Status</th></tr>
          </thead>
          <tbody>
            {data!.items.map((student) => (
              <tr key={student.id}>
                <td>{student.nis}</td>
                <td>{student.full_name}</td>
                <td>{student.gender ?? "—"}</td>
                <td>{student.birth_date ?? "—"}</td>
                <td>{student.status}</td>
              </tr>
            ))}
            {data!.items.length === 0 ? <tr><td colSpan={5} className="muted">Belum ada siswa.</td></tr> : null}
          </tbody>
        </table>
      )}

      <form onSubmit={create} className="formGrid" style={{ marginTop: "1.2rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
        <Field label="NIS"><input value={form.nis} onChange={(e) => setForm({ ...form, nis: e.target.value })} required /></Field>
        <Field label="NISN (opsional)"><input value={form.nisn} onChange={(e) => setForm({ ...form, nisn: e.target.value })} /></Field>
        <Field label="Nama lengkap"><input value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} required /></Field>
        <Field label="Gender">
          <select value={form.gender} onChange={(e) => setForm({ ...form, gender: e.target.value })}>
            <option value="">—</option><option value="L">Laki-laki</option><option value="P">Perempuan</option>
          </select>
        </Field>
        <Field label="Tanggal lahir"><input type="date" value={form.birth_date} onChange={(e) => setForm({ ...form, birth_date: e.target.value })} /></Field>
        <button className="btn" disabled={busy}>{busy ? "…" : "Tambah siswa"}</button>
      </form>
      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </Panel>
  );
}

export default function StudentsPage() {
  return (
    <RequireAuth>
      <Shell title="Siswa" subtitle="Master data peserta didik">
        <StudentsPanel />
      </Shell>
    </RequireAuth>
  );
}
