"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Schedule = {
  id: string;
  teaching_assignment_id: string;
  day_of_week: number;
  starts_at: string;
  ends_at: string;
  room: string;
  subject_name: string;
  class_name: string;
  teacher_name: string;
};
type Assignment = { id: string; teacher_name: string; subject_name: string; class_name: string };
type Teacher = { id: string; full_name: string };
type Subject = { id: string; name: string };
type ClassGroup = { id: string; name: string };

const DAYS = ["Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"];

function SchedulesPanel() {
  const schedules = useData<{ items: Schedule[] }>(() => api("/schedules"), "");
  const assignments = useData<{ items: Assignment[] }>(() => api("/teaching-assignments"), "");
  const teachers = useData<{ items: Teacher[] }>(() => api("/teachers"), "");
  const subjects = useData<{ items: Subject[] }>(() => api("/subjects"), "");
  const groups = useData<{ items: ClassGroup[] }>(() => api("/class-groups"), "");

  const [assignForm, setAssignForm] = useState({ teacher_id: "", subject_id: "", class_group_id: "" });
  const [scheduleForm, setScheduleForm] = useState({ teaching_assignment_id: "", day_of_week: 1, starts_at: "07:00", ends_at: "08:30", room: "" });
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const createAssignment = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/teaching-assignments", { method: "POST", body: assignForm });
      setAssignForm({ teacher_id: "", subject_id: "", class_group_id: "" });
      setStatus({ kind: "ok", text: "Penugasan mengajar dibuat." });
      assignments.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const createSchedule = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/schedules", { method: "POST", body: scheduleForm });
      setScheduleForm({ teaching_assignment_id: "", day_of_week: 1, starts_at: "07:00", ends_at: "08:30", room: "" });
      setStatus({ kind: "ok", text: "Jadwal ditambahkan." });
      schedules.reload();
    } catch (err) {
      setStatus({ kind: "error", text: `Gagal: ${errMsg(err)}` });
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Panel title={`Jadwal mengajar${schedules.data ? ` (${schedules.data.items.length} slot)` : ""}`}>
        {schedules.loading ? <p className="muted">Memuat…</p> : schedules.error ? <Notice kind="error">{schedules.error}</Notice> : (
          <table>
            <thead><tr><th>Hari</th><th>Jam</th><th>Mapel</th><th>Kelas</th><th>Guru</th><th>Ruang</th></tr></thead>
            <tbody>
              {schedules.data!.items.map((schedule) => (
                <tr key={schedule.id}>
                  <td>{DAYS[schedule.day_of_week]}</td>
                  <td>{schedule.starts_at}–{schedule.ends_at}</td>
                  <td>{schedule.subject_name}</td>
                  <td>{schedule.class_name}</td>
                  <td>{schedule.teacher_name}</td>
                  <td>{schedule.room || "—"}</td>
                </tr>
              ))}
              {schedules.data!.items.length === 0 ? <tr><td colSpan={6} className="muted">Belum ada jadwal.</td></tr> : null}
            </tbody>
          </table>
        )}
      </Panel>

      <Panel title="Penugasan mengajar (guru-mapel-kelas)">
        <form onSubmit={createAssignment} className="formGrid">
          <Field label="Guru">
            <select value={assignForm.teacher_id} onChange={(e) => setAssignForm({ ...assignForm, teacher_id: e.target.value })} required>
              <option value="">Pilih…</option>
              {(teachers.data?.items ?? []).map((teacher) => <option key={teacher.id} value={teacher.id}>{teacher.full_name}</option>)}
            </select>
          </Field>
          <Field label="Mapel">
            <select value={assignForm.subject_id} onChange={(e) => setAssignForm({ ...assignForm, subject_id: e.target.value })} required>
              <option value="">Pilih…</option>
              {(subjects.data?.items ?? []).map((subject) => <option key={subject.id} value={subject.id}>{subject.name}</option>)}
            </select>
          </Field>
          <Field label="Rombel">
            <select value={assignForm.class_group_id} onChange={(e) => setAssignForm({ ...assignForm, class_group_id: e.target.value })} required>
              <option value="">Pilih…</option>
              {(groups.data?.items ?? []).map((group) => <option key={group.id} value={group.id}>{group.name}</option>)}
            </select>
          </Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Buat penugasan"}</button>
        </form>
        {assignments.data && assignments.data.items.length > 0 ? (
          <p className="muted" style={{ fontSize: "0.78rem" }}>
            {assignments.data.items.length} penugasan aktif.
          </p>
        ) : null}
      </Panel>

      <Panel title="Tambah slot jadwal">
        <form onSubmit={createSchedule} className="formGrid">
          <Field label="Penugasan">
            <select value={scheduleForm.teaching_assignment_id} onChange={(e) => setScheduleForm({ ...scheduleForm, teaching_assignment_id: e.target.value })} required>
              <option value="">Pilih…</option>
              {(assignments.data?.items ?? []).map((assignment) => (
                <option key={assignment.id} value={assignment.id}>
                  {assignment.subject_name} · {assignment.class_name} · {assignment.teacher_name}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Hari">
            <select value={scheduleForm.day_of_week} onChange={(e) => setScheduleForm({ ...scheduleForm, day_of_week: Number(e.target.value) })}>
              {DAYS.map((day, index) => <option key={day} value={index}>{day}</option>)}
            </select>
          </Field>
          <Field label="Mulai"><input type="time" value={scheduleForm.starts_at} onChange={(e) => setScheduleForm({ ...scheduleForm, starts_at: e.target.value })} required /></Field>
          <Field label="Selesai"><input type="time" value={scheduleForm.ends_at} onChange={(e) => setScheduleForm({ ...scheduleForm, ends_at: e.target.value })} required /></Field>
          <Field label="Ruang"><input value={scheduleForm.room} onChange={(e) => setScheduleForm({ ...scheduleForm, room: e.target.value })} /></Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Tambah jadwal"}</button>
        </form>
      </Panel>

      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </>
  );
}

export default function SchedulesPage() {
  return (
    <RequireAuth>
      <Shell title="Jadwal" subtitle="Penugasan dan jadwal mengajar dengan pengecekan konflik">
        <SchedulesPanel />
      </Shell>
    </RequireAuth>
  );
}
