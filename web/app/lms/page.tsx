"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Assignment = { id: string; teacher_name: string; subject_name: string; class_name: string };
type Material = { id: string; title: string; description: string; attachment_key: string | null; created_at: string };
type Task = { id: string; title: string; description: string; due_date: string; attachment_key: string | null };
type Submission = { id: string; full_name: string; note: string | null; score: number | null; feedback: string | null; submitted_at: string };

function LmsPanel() {
  const assignments = useData<{ items: Assignment[] }>(() => api("/teaching-assignments"), "");
  const [assignmentId, setAssignmentId] = useState("");
  const materials = useData<{ items: Material[] }>(
    () => (assignmentId ? api(`/lms/teaching-assignments/${assignmentId}/materials`) : Promise.resolve({ items: [] })),
    assignmentId,
  );
  const tasks = useData<{ items: Task[] }>(
    () => (assignmentId ? api(`/lms/teaching-assignments/${assignmentId}/assignments`) : Promise.resolve({ items: [] })),
    assignmentId,
  );

  const [materialForm, setMaterialForm] = useState({ title: "", description: "" });
  const [taskForm, setTaskForm] = useState({ title: "", description: "", due_date: "" });
  const [materialFile, setMaterialFile] = useState<File | null>(null);
  const [taskFile, setTaskFile] = useState<File | null>(null);
  const [selectedTask, setSelectedTask] = useState("");
  const submissions = useData<{ items: Submission[] }>(
    () => (selectedTask ? api(`/lms/assignments/${selectedTask}/submissions`) : Promise.resolve({ items: [] })),
    selectedTask,
  );
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const uploadAttachment = async (file: File): Promise<string | undefined> => {
    const { upload_url, attachment_key } = await api<{ upload_url: string; attachment_key: string }>(
      "/lms/presign",
      { method: "POST", body: { filename: file.name } },
    );
    const res = await fetch(upload_url, { method: "PUT", body: file, headers: { "Content-Type": file.type || "application/octet-stream" } });
    if (!res.ok) throw new Error("Unggah lampiran gagal");
    return attachment_key;
  };

  const openAttachment = async (key: string) => {
    try {
      const { url } = await api<{ url: string }>(`/lms/attachment-url?key=${encodeURIComponent(key)}`);
      window.open(url, "_blank", "noopener");
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    }
  };

  const run = async (fn: () => Promise<unknown>, okText: string) => {
    setBusy(true);
    setStatus(null);
    try {
      await fn();
      setStatus({ kind: "ok", text: okText });
      materials.reload();
      tasks.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const gradeSubmission = async (id: string, score: string) => {
    if (!score) return;
    try {
      await api(`/lms/submissions/${id}/grade`, { method: "PATCH", body: { score: Number(score) } });
      setStatus({ kind: "ok", text: "Nilai tersimpan." });
      submissions.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <>
      <Panel title="Penugasan mengajar">
        <div className="formGrid">
          <Field label="Mapel · Kelas · Guru">
            <select value={assignmentId} onChange={(e) => setAssignmentId(e.target.value)}>
              <option value="">Pilih…</option>
              {(assignments.data?.items ?? []).map((a) => (
                <option key={a.id} value={a.id}>{a.subject_name} · {a.class_name} · {a.teacher_name}</option>
              ))}
            </select>
          </Field>
        </div>
      </Panel>

      {assignmentId ? (
        <>
          <Panel title="Materi">
            {materials.data?.items.length ? (
              <ul style={{ margin: 0, paddingLeft: "1.2rem" }}>
                {materials.data.items.map((m) => (
                  <li key={m.id}>
                    <strong>{m.title}</strong> — {m.description || <span className="muted">tanpa deskripsi</span>}{" "}
                    <span className="muted">({m.created_at})</span>{" "}
                    {m.attachment_key ? (
                      <button className="btn small ghost" onClick={() => openAttachment(m.attachment_key!)}>Lampiran</button>
                    ) : null}
                  </li>
                ))}
              </ul>
            ) : <p className="muted">Belum ada materi.</p>}
            <form onSubmit={(e) => { e.preventDefault(); run(async () => {
              const attachmentKey = materialFile ? await uploadAttachment(materialFile) : undefined;
              await api(`/lms/teaching-assignments/${assignmentId}/materials`, { method: "POST", body: { ...materialForm, attachment_key: attachmentKey } });
            }, "Materi ditambahkan.").then(() => { setMaterialForm({ title: "", description: "" }); setMaterialFile(null); }); }} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
              <Field label="Judul materi"><input value={materialForm.title} onChange={(e) => setMaterialForm({ ...materialForm, title: e.target.value })} required /></Field>
              <Field label="Deskripsi"><input value={materialForm.description} onChange={(e) => setMaterialForm({ ...materialForm, description: e.target.value })} /></Field>
              <Field label="Lampiran (opsional)"><input type="file" onChange={(e) => setMaterialFile(e.target.files?.[0] ?? null)} /></Field>
              <button className="btn" disabled={busy}>Tambah materi</button>
            </form>
          </Panel>

          <Panel title="Tugas">
            <table>
              <thead><tr><th>Judul</th><th>Deadline</th><th>Lampiran</th><th></th></tr></thead>
              <tbody>
                {(tasks.data?.items ?? []).map((t) => (
                  <tr key={t.id} style={{ background: t.id === selectedTask ? "rgba(242,187,73,0.06)" : undefined, cursor: "pointer" }}
                      onClick={() => setSelectedTask(t.id)}>
                    <td>{t.title}</td><td>{t.due_date || "—"}</td>
                    <td>{t.attachment_key ? <button className="btn small ghost" onClick={(e) => { e.stopPropagation(); openAttachment(t.attachment_key!); }}>Buka</button> : <span className="muted">—</span>}</td>
                    <td>{t.id === selectedTask ? <Badge kind="info">dipilih</Badge> : null}</td>
                  </tr>
                ))}
                {(tasks.data?.items ?? []).length === 0 ? <tr><td colSpan={4} className="muted">Belum ada tugas.</td></tr> : null}
              </tbody>
            </table>
            <form onSubmit={(e) => { e.preventDefault(); run(async () => {
              const attachmentKey = taskFile ? await uploadAttachment(taskFile) : undefined;
              await api(`/lms/teaching-assignments/${assignmentId}/assignments`, { method: "POST", body: { ...taskForm, attachment_key: attachmentKey } });
            }, "Tugas ditambahkan.").then(() => { setTaskForm({ title: "", description: "", due_date: "" }); setTaskFile(null); }); }} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
              <Field label="Judul tugas"><input value={taskForm.title} onChange={(e) => setTaskForm({ ...taskForm, title: e.target.value })} required /></Field>
              <Field label="Deskripsi"><input value={taskForm.description} onChange={(e) => setTaskForm({ ...taskForm, description: e.target.value })} /></Field>
              <Field label="Deadline"><input type="date" value={taskForm.due_date} onChange={(e) => setTaskForm({ ...taskForm, due_date: e.target.value })} /></Field>
              <Field label="Lampiran (opsional)"><input type="file" onChange={(e) => setTaskFile(e.target.files?.[0] ?? null)} /></Field>
              <button className="btn" disabled={busy}>Tambah tugas</button>
            </form>
          </Panel>

          {selectedTask ? (
            <Panel title="Submission tugas terpilih">
              {submissions.data?.items.length ? (
                <table>
                  <thead><tr><th>Nama</th><th>Catatan</th><th>Waktu</th><th>Nilai</th></tr></thead>
                  <tbody>
                    {submissions.data.items.map((s) => (
                      <tr key={s.id}>
                        <td>{s.full_name}</td>
                        <td className="muted">{s.note || "—"}</td>
                        <td>{s.submitted_at}</td>
                        <td>
                          {s.score != null ? s.score : (
                            <input placeholder="nilai" style={{ width: 80 }}
                              onKeyDown={(e) => { if (e.key === "Enter") gradeSubmission(s.id, (e.target as HTMLInputElement).value); }} />
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              ) : <p className="muted">Belum ada submission.</p>}
            </Panel>
          ) : null}
        </>
      ) : null}

      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </>
  );
}

export default function LmsPage() {
  return (
    <RequireAuth>
      <Shell title="LMS" subtitle="Materi, tugas, dan penilaian submission">
        <LmsPanel />
      </Shell>
    </RequireAuth>
  );
}
