"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Schedule = { id: string; day_of_week: number; starts_at: string; ends_at: string; subject_name: string; class_name: string; teacher_name: string };
type Teacher = { id: string; full_name: string };
type Substitution = {
  id: string;
  substitution_date: string;
  substitute_teacher_name: string;
  original_teacher_name: string;
  subject_name: string;
  class_name: string;
  starts_at: string;
  ends_at: string;
  reason: string;
};

const DAYS = ["Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"];

function SubstitutionsPanel() {
  const [date, setDate] = useState(todayISO());
  const schedules = useData<{ items: Schedule[] }>(() => api("/schedules"), "");
  const teachers = useData<{ items: Teacher[] }>(() => api("/teachers"), "");
  const substitutions = useData<{ items: Substitution[] }>(
    () => api(`/schedule-substitutions?date=${date}`),
    date,
  );

  const [form, setForm] = useState({ schedule_id: "", substitute_teacher_id: "", reason: "" });
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/schedule-substitutions", { method: "POST", body: { date, ...form } });
      setForm({ schedule_id: "", substitute_teacher_id: "", reason: "" });
      setStatus({ kind: "ok", text: "Guru pengganti ditetapkan." });
      substitutions.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Panel title={`Guru pengganti — ${date}`}>
      <div className="formGrid" style={{ marginBottom: "1rem" }}>
        <Field label="Tanggal">
          <input type="date" value={date} onChange={(e) => setDate(e.target.value)} />
        </Field>
      </div>

      {substitutions.loading ? <p className="muted">Memuat…</p> : substitutions.error ? <Notice kind="error">{substitutions.error}</Notice> : (
        <table>
          <thead><tr><th>Jam</th><th>Mapel / Kelas</th><th>Guru asli</th><th>Digantikan</th><th>Alasan</th></tr></thead>
          <tbody>
            {substitutions.data!.items.map((substitution) => (
              <tr key={substitution.id}>
                <td>{substitution.starts_at}–{substitution.ends_at}</td>
                <td>{substitution.subject_name} / {substitution.class_name}</td>
                <td>{substitution.original_teacher_name}</td>
                <td>{substitution.substitute_teacher_name}</td>
                <td className="muted">{substitution.reason || "—"}</td>
              </tr>
            ))}
            {substitutions.data!.items.length === 0 ? <tr><td colSpan={5} className="muted">Tidak ada penggantian pada tanggal ini.</td></tr> : null}
          </tbody>
        </table>
      )}

      <form onSubmit={create} className="formGrid" style={{ marginTop: "1.2rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
        <Field label="Slot jadwal">
          <select value={form.schedule_id} onChange={(e) => setForm({ ...form, schedule_id: e.target.value })} required>
            <option value="">Pilih…</option>
            {(schedules.data?.items ?? []).map((schedule) => (
              <option key={schedule.id} value={schedule.id}>
                {DAYS[schedule.day_of_week]} {schedule.starts_at}–{schedule.ends_at} · {schedule.subject_name} · {schedule.class_name} · {schedule.teacher_name}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Guru pengganti">
          <select value={form.substitute_teacher_id} onChange={(e) => setForm({ ...form, substitute_teacher_id: e.target.value })} required>
            <option value="">Pilih…</option>
            {(teachers.data?.items ?? []).map((teacher) => (
              <option key={teacher.id} value={teacher.id}>{teacher.full_name}</option>
            ))}
          </select>
        </Field>
        <Field label="Alasan"><input value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} /></Field>
        <button className="btn" disabled={busy}>{busy ? "…" : "Tetapkan"}</button>
      </form>
      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </Panel>
  );
}

export default function SubstitutionsPage() {
  return (
    <RequireAuth>
      <Shell title="Guru Pengganti" subtitle="Perubahan jadwal harian">
        <SubstitutionsPanel />
      </Shell>
    </RequireAuth>
  );
}
