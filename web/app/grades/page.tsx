"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Assignment = { id: string; teacher_name: string; subject_name: string; class_name: string };
type Grade = { id: string; student_id: string; nis: string; full_name: string; grade_type: string; title: string; score: number };
type Student = { id: string; nis: string; full_name: string };

function GradesPanel() {
  const assignments = useData<{ items: Assignment[] }>(() => api("/teaching-assignments"), "");
  const [assignmentId, setAssignmentId] = useState("");
  const grades = useData<{ items: Grade[]; titles: string[] }>(
    () => (assignmentId ? api(`/grades/teaching-assignments/${assignmentId}`) : Promise.resolve({ items: [], titles: [] })),
    assignmentId,
  );
  const students = useData<{ items: Student[] }>(() => api("/students"), "");

  const [form, setForm] = useState({ title: "", grade_type: "tugas" });
  const [scores, setScores] = useState<Record<string, string>>({});
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    const entries = Object.entries(scores)
      .filter(([, score]) => score !== "")
      .map(([student_id, score]) => ({ student_id, score: Number(score) }));
    if (entries.length === 0) {
      setStatus({ kind: "error", text: "Isi minimal satu nilai." });
      return;
    }
    setBusy(true);
    setStatus(null);
    try {
      const result = await api<{ records: number }>(`/grades/teaching-assignments/${assignmentId}`, {
        method: "POST",
        body: { ...form, scores: entries },
      });
      setStatus({ kind: "ok", text: `${result.records} nilai tersimpan (upsert).` });
      setScores({});
      grades.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Panel title="Pilih penugasan mengajar">
        <div className="formGrid">
          <Field label="Mapel · Kelas · Guru">
            <select value={assignmentId} onChange={(e) => setAssignmentId(e.target.value)}>
              <option value="">Pilih…</option>
              {(assignments.data?.items ?? []).map((assignment) => (
                <option key={assignment.id} value={assignment.id}>
                  {assignment.subject_name} · {assignment.class_name} · {assignment.teacher_name}
                </option>
              ))}
            </select>
          </Field>
        </div>
      </Panel>

      {assignmentId ? (
        <Panel title={`Input nilai — ${grades.data?.titles.length ?? 0} judul sudah ada`}>
          <form onSubmit={submit}>
            <div className="formGrid">
              <Field label="Judul penilaian (mis. Tugas 1)">
                <input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} required />
              </Field>
              <Field label="Jenis">
                <select value={form.grade_type} onChange={(e) => setForm({ ...form, grade_type: e.target.value })}>
                  <option value="tugas">Tugas</option>
                  <option value="uh">Ulangan Harian</option>
                </select>
              </Field>
            </div>
            <table style={{ marginTop: "1rem" }}>
              <thead><tr><th>Nama</th><th>NIS</th><th>Nilai (0–100)</th></tr></thead>
              <tbody>
                {(students.data?.items ?? []).map((student) => (
                  <tr key={student.id}>
                    <td>{student.full_name}</td>
                    <td className="muted">{student.nis}</td>
                    <td style={{ maxWidth: 140 }}>
                      <input
                        type="number" min={0} max={100} step="0.01"
                        value={scores[student.id] ?? ""}
                        onChange={(e) => setScores({ ...scores, [student.id]: e.target.value })}
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            <div style={{ marginTop: "1rem" }}>
              <button className="btn" disabled={busy}>{busy ? "…" : "Simpan nilai"}</button>
            </div>
          </form>
          {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
        </Panel>
      ) : null}
    </>
  );
}

export default function GradesPage() {
  return (
    <RequireAuth>
      <Shell title="Nilai Harian" subtitle="Input tugas & ulangan harian per kelas">
        <GradesPanel />
      </Shell>
    </RequireAuth>
  );
}
