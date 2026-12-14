"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type CalendarEvent = { id: string; event_date: string; kind: string; description: string };

function CalendarPanel() {
  const [month, setMonth] = useState(new Date().toISOString().slice(0, 7));
  const events = useData<{ items: CalendarEvent[] }>(
    () => api(`/calendar?month=${month}`),
    month,
  );
  const [form, setForm] = useState({ date: new Date().toISOString().slice(0, 10), kind: "holiday", description: "" });
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/calendar", { method: "POST", body: form });
      setForm({ ...form, description: "" });
      setStatus({ kind: "ok", text: "Acara kalender ditambahkan." });
      events.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const remove = async (id: string) => {
    try {
      await api(`/calendar/${id}`, { method: "DELETE" });
      events.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <Panel title={`Kalender akademik — ${month}`}>
      <div className="formGrid" style={{ marginBottom: "1rem" }}>
        <Field label="Bulan">
          <input type="month" value={month} onChange={(e) => setMonth(e.target.value)} />
        </Field>
      </div>

      {events.loading ? <p className="muted">Memuat…</p> : events.error ? <Notice kind="error">{events.error}</Notice> : (
        <table>
          <thead><tr><th>Tanggal</th><th>Jenis</th><th>Keterangan</th><th></th></tr></thead>
          <tbody>
            {events.data!.items.map((event) => (
              <tr key={event.id}>
                <td>{event.event_date}</td>
                <td>{event.kind === "holiday" ? <Badge kind="bad">libur</Badge> : <Badge kind="info">kegiatan</Badge>}</td>
                <td>{event.description}</td>
                <td><button className="btn small ghost" onClick={() => remove(event.id)}>Hapus</button></td>
              </tr>
            ))}
            {events.data!.items.length === 0 ? <tr><td colSpan={4} className="muted">Tidak ada acara.</td></tr> : null}
          </tbody>
        </table>
      )}

      <form onSubmit={create} className="formGrid" style={{ marginTop: "1.2rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
        <Field label="Tanggal"><input type="date" value={form.date} onChange={(e) => setForm({ ...form, date: e.target.value })} required /></Field>
        <Field label="Jenis">
          <select value={form.kind} onChange={(e) => setForm({ ...form, kind: e.target.value })}>
            <option value="holiday">Hari libur</option>
            <option value="activity">Kegiatan sekolah</option>
          </select>
        </Field>
        <Field label="Keterangan"><input value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} required /></Field>
        <button className="btn" disabled={busy}>{busy ? "…" : "Tambah"}</button>
      </form>
      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </Panel>
  );
}

export default function CalendarPage() {
  return (
    <RequireAuth>
      <Shell title="Kalender Akademik" subtitle="Hari libur & kegiatan — dasar perhitungan hari efektif rekap">
        <CalendarPanel />
      </Shell>
    </RequireAuth>
  );
}
