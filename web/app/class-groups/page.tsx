"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type ClassGroup = { id: string; name: string; grade_level: number; student_count: number; semester_id: string; homeroom_teacher_id: string };
type Teacher = { id: string; full_name: string };
type Student = { id: string; nis: string; full_name: string };

function ClassGroupsPanel() {
  const groups = useData<{ items: ClassGroup[] }>(() => api("/class-groups"), "");
  const teachers = useData<{ items: Teacher[] }>(() => api("/teachers"), "");
  const students = useData<{ items: Student[] }>(() => api("/students"), "");

  const [form, setForm] = useState({ name: "", grade_level: 7, homeroom_teacher_id: "" });
  const [enroll, setEnroll] = useState({ class_group_id: "", student_id: "" });
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/class-groups", { method: "POST", body: form });
      setForm({ name: "", grade_level: 7, homeroom_teacher_id: "" });
      setStatus({ kind: "ok", text: "Rombel dibuat (semester aktif)." });
      groups.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const doEnroll = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api(`/class-groups/${enroll.class_group_id}/enroll`, { method: "POST", body: { student_id: enroll.student_id } });
      setStatus({ kind: "ok", text: "Siswa masuk rombel." });
      setEnroll({ class_group_id: "", student_id: "" });
      groups.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Panel title={`Rombel semester aktif${groups.data ? ` (${groups.data.items.length})` : ""}`}>
        {groups.loading ? <p className="muted">Memuat…</p> : groups.error ? <Notice kind="error">{groups.error}</Notice> : (
          <table>
            <thead><tr><th>Kelas</th><th>Tingkat</th><th>Jumlah siswa</th></tr></thead>
            <tbody>
              {groups.data!.items.map((group) => (
                <tr key={group.id}><td>{group.name}</td><td>{group.grade_level}</td><td>{group.student_count}</td></tr>
              ))}
              {groups.data!.items.length === 0 ? <tr><td colSpan={3} className="muted">Belum ada rombel.</td></tr> : null}
            </tbody>
          </table>
        )}

        <form onSubmit={create} className="formGrid" style={{ marginTop: "1.2rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
          <Field label="Nama (mis. 7A)"><input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required /></Field>
          <Field label="Tingkat">
            <select value={form.grade_level} onChange={(e) => setForm({ ...form, grade_level: Number(e.target.value) })}>
              {[7, 8, 9, 10, 11, 12].map((level) => <option key={level} value={level}>{level}</option>)}
            </select>
          </Field>
          <Field label="Wali kelas">
            <select value={form.homeroom_teacher_id} onChange={(e) => setForm({ ...form, homeroom_teacher_id: e.target.value })}>
              <option value="">—</option>
              {(teachers.data?.items ?? []).map((teacher) => <option key={teacher.id} value={teacher.id}>{teacher.full_name}</option>)}
            </select>
          </Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Buat rombel"}</button>
        </form>
      </Panel>

      <Panel title="Masukkan siswa ke rombel">
        <form onSubmit={doEnroll} className="formGrid">
          <Field label="Rombel">
            <select value={enroll.class_group_id} onChange={(e) => setEnroll({ ...enroll, class_group_id: e.target.value })} required>
              <option value="">Pilih rombel…</option>
              {(groups.data?.items ?? []).map((group) => <option key={group.id} value={group.id}>{group.name}</option>)}
            </select>
          </Field>
          <Field label="Siswa">
            <select value={enroll.student_id} onChange={(e) => setEnroll({ ...enroll, student_id: e.target.value })} required>
              <option value="">Pilih siswa…</option>
              {(students.data?.items ?? []).map((student) => (
                <option key={student.id} value={student.id}>{student.nis} · {student.full_name}</option>
              ))}
            </select>
          </Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Masukkan"}</button>
        </form>
      </Panel>

      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </>
  );
}

export default function ClassGroupsPage() {
  return (
    <RequireAuth>
      <Shell title="Rombel" subtitle="Kelas paralel dan penempatan siswa">
        <ClassGroupsPanel />
      </Shell>
    </RequireAuth>
  );
}
