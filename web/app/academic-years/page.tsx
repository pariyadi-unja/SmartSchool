"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Year = { id: string; name: string; starts_on: string; ends_on: string; is_active: boolean };
type Semester = { id: string; name: string; starts_on: string; ends_on: string; is_active: boolean };

function AcademicYearsPanel() {
  const years = useData<{ items: Year[] }>(() => api("/academic-years"), "");
  const [selectedYear, setSelectedYear] = useState<string | null>(null);
  const yearId = selectedYear ?? years.data?.items[0]?.id ?? null;

  const [yearForm, setYearForm] = useState({ name: "", starts_on: "", ends_on: "" });
  const [semForm, setSemForm] = useState({ name: "odd", starts_on: "", ends_on: "" });
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const createYear = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/academic-years", { method: "POST", body: yearForm });
      setYearForm({ name: "", starts_on: "", ends_on: "" });
      setStatus({ kind: "ok", text: "Tahun ajaran dibuat." });
      years.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const activate = async (id: string) => {
    setStatus(null);
    try {
      await api(`/academic-years/${id}/activate`, { method: "POST", body: {} });
      setStatus({ kind: "ok", text: "Tahun ajaran diaktifkan." });
      years.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    }
  };

  const createSemester = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!yearId) return;
    setBusy(true);
    setStatus(null);
    try {
      await api("/semesters", { method: "POST", body: { academic_year_id: yearId, ...semForm } });
      setSemForm({ name: "odd", starts_on: "", ends_on: "" });
      setStatus({ kind: "ok", text: "Semester dibuat." });
      years.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const activateSemester = async (id: string) => {
    setStatus(null);
    try {
      await api(`/semesters/${id}/activate`, { method: "POST", body: {} });
      setStatus({ kind: "ok", text: "Semester diaktifkan." });
      years.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <>
      <Panel title="Tahun ajaran">
        {years.loading ? <p className="muted">Memuat…</p> : years.error ? <Notice kind="error">{years.error}</Notice> : (
          <table>
            <thead><tr><th>Nama</th><th>Periode</th><th>Status</th><th></th></tr></thead>
            <tbody>
              {years.data!.items.map((year) => (
                <tr
                  key={year.id}
                  onClick={() => setSelectedYear(year.id)}
                  style={{ cursor: "pointer", background: year.id === yearId ? "rgba(242,187,73,0.06)" : undefined }}
                >
                  <td>{year.name}</td>
                  <td>{year.starts_on} → {year.ends_on}</td>
                  <td>{year.is_active ? <Badge kind="ok">aktif</Badge> : <Badge kind="">nonaktif</Badge>}</td>
                  <td>{year.is_active ? null : <button className="btn small" onClick={(e) => { e.stopPropagation(); activate(year.id); }}>Aktifkan</button>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}

        <form onSubmit={createYear} className="formGrid" style={{ marginTop: "1.2rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
          <Field label="Nama (mis. 2026/2027)"><input value={yearForm.name} onChange={(e) => setYearForm({ ...yearForm, name: e.target.value })} required /></Field>
          <Field label="Mulai"><input type="date" value={yearForm.starts_on} onChange={(e) => setYearForm({ ...yearForm, starts_on: e.target.value })} required /></Field>
          <Field label="Selesai"><input type="date" value={yearForm.ends_on} onChange={(e) => setYearForm({ ...yearForm, ends_on: e.target.value })} required /></Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Tambah tahun"}</button>
        </form>
      </Panel>

      <Panel title="Semester">
        {yearId ? (
          <form onSubmit={createSemester} className="formGrid">
            <Field label="Semester">
              <select value={semForm.name} onChange={(e) => setSemForm({ ...semForm, name: e.target.value })}>
                <option value="odd">Ganjil</option>
                <option value="even">Genap</option>
              </select>
            </Field>
            <Field label="Mulai"><input type="date" value={semForm.starts_on} onChange={(e) => setSemForm({ ...semForm, starts_on: e.target.value })} required /></Field>
            <Field label="Selesai"><input type="date" value={semForm.ends_on} onChange={(e) => setSemForm({ ...semForm, ends_on: e.target.value })} required /></Field>
            <button className="btn" disabled={busy}>{busy ? "…" : "Tambah semester"}</button>
          </form>
        ) : (
          <p className="muted">Pilih atau buat tahun ajaran terlebih dahulu.</p>
        )}
        <p className="muted" style={{ fontSize: "0.78rem" }}>
          Aktivasi semester dilakukan dari daftar semester aktif — semester aktif menentukan rombel & jadwal berjalan.
        </p>
      </Panel>

      <Panel title="Semester aktif">
        <ActiveSemester onActivate={activateSemester} onChanged={() => years.reload()} setStatus={setStatus} />
      </Panel>

      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </>
  );
}

function ActiveSemester({ onActivate, onChanged, setStatus }: {
  onActivate: (id: string) => void;
  onChanged: () => void;
  setStatus: (s: { kind: "ok" | "error"; text: string } | null) => void;
}) {
  // List semesters for the active year is not exposed directly; use /semesters/active
  // for display and activate-from-list for switching.
  const active = useData<{ semester: Semester }>(() => api("/semesters/active"), "");
  if (active.error) return <p className="muted">Belum ada semester aktif.</p>;
  if (!active.data) return <p className="muted">Memuat…</p>;
  const sem = active.data.semester;
  return (
    <p>
      Semester {sem.name === "odd" ? "ganjil" : "genap"} · {sem.starts_on} → {sem.ends_on}{" "}
      <Badge kind="info">aktif</Badge>
    </p>
  );
}

export default function AcademicYearsPage() {
  return (
    <RequireAuth>
      <Shell title="Tahun Ajaran" subtitle="Periode akademik dan semester">
        <AcademicYearsPanel />
      </Shell>
    </RequireAuth>
  );
}
