"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Assignment = { id: string; subject_name: string; class_name: string; teacher_name: string };
type Exam = { id: string; title: string; starts_at: string; ends_at: string; duration_minutes: number; published: boolean; question_count: number };
type Question = { id: string; kind: string; question: string; points: number; order_no: number };
type Participant = { id: string; full_name: string; status: string; mcq_score: string; essay_score: string; final_score: string };

function EssayGrader({ examId, participantId, questions, onDone, onError }: {
  examId: string;
  participantId: string;
  questions: Question[];
  onDone: () => void;
  onError: (message: string) => void;
}) {
  const [scores, setScores] = useState<Record<string, string>>({});
  const [saving, setSaving] = useState(false);

  if (questions.length === 0) return <span className="muted">tidak ada esai</span>;

  const submit = async () => {
    setSaving(true);
    try {
      const payload: Record<string, number> = {};
      for (const question of questions) {
        const value = scores[question.id];
        if (value !== undefined && value !== "") payload[question.id] = Number(value);
      }
      await api(`/cbt/exams/${examId}/participants/${participantId}/grade`, {
        method: "POST",
        body: { scores: payload },
      });
      onDone();
    } catch (e) {
      onError(errMsg(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={{ display: "flex", flexWrap: "wrap", gap: 4, alignItems: "center" }}>
      {questions.map((question) => (
        <input
          key={question.id}
          type="number" min={0} max={question.points} step="0.5"
          placeholder={`max ${question.points}`}
          title={question.question}
          style={{ width: 90 }}
          value={scores[question.id] ?? ""}
          onChange={(e) => setScores({ ...scores, [question.id]: e.target.value })}
        />
      ))}
      <button className="btn small" onClick={submit} disabled={saving}>{saving ? "…" : "Simpan"}</button>
    </div>
  );
}

function CbtPanel() {
  const assignments = useData<{ items: Assignment[] }>(() => api("/teaching-assignments"), "");
  const [assignmentId, setAssignmentId] = useState("");
  const exams = useData<{ items: Exam[] }>(
    () => (assignmentId ? api(`/cbt/teaching-assignments/${assignmentId}/exams`) : Promise.resolve({ items: [] })),
    assignmentId,
  );
  const [selectedExam, setSelectedExam] = useState("");
  const questions = useData<{ items: Question[] }>(
    () => (selectedExam ? api(`/cbt/exams/${selectedExam}/questions`) : Promise.resolve({ items: [] })),
    selectedExam,
  );
  const participants = useData<{ items: Participant[] }>(
    () => (selectedExam ? api(`/cbt/exams/${selectedExam}/participants`) : Promise.resolve({ items: [] })),
    selectedExam,
  );

  const [examForm, setExamForm] = useState({ title: "", starts_at: "", ends_at: "", duration_minutes: 30 });
  const [questionForm, setQuestionForm] = useState({ kind: "multiple_choice", question: "", options: "A. ,B. ,C. ,D. ", answer_key: "", points: 10 });
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const run = async (fn: () => Promise<unknown>, okText: string, reload?: () => void) => {
    setBusy(true);
    setStatus(null);
    try {
      await fn();
      setStatus({ kind: "ok", text: okText });
      exams.reload();
      questions.reload();
      participants.reload();
      if (reload) reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const addQuestion = async (e: React.FormEvent) => {
    e.preventDefault();
    await run(() => api(`/cbt/exams/${selectedExam}/questions`, {
      method: "POST",
      body: {
        ...questionForm,
        options: questionForm.options.split(",").map((o) => o.trim()).filter(Boolean),
      },
    }), "Soal ditambahkan.").then(() => setQuestionForm({ ...questionForm, question: "", answer_key: "" }));
  };

  return (
    <>
      <Panel title="Penugasan mengajar">
        <div className="formGrid">
          <Field label="Mapel · Kelas · Guru">
            <select value={assignmentId} onChange={(e) => { setAssignmentId(e.target.value); setSelectedExam(""); }}>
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
          <Panel title="Ujian">
            <table>
              <thead><tr><th>Judul</th><th>Jendela</th><th>Durasi</th><th>Soal</th><th>Status</th><th></th></tr></thead>
              <tbody>
                {(exams.data?.items ?? []).map((exam) => (
                  <tr key={exam.id} style={{ background: exam.id === selectedExam ? "rgba(242,187,73,0.06)" : undefined, cursor: "pointer" }}
                      onClick={() => setSelectedExam(exam.id)}>
                    <td>{exam.title}</td>
                    <td>{exam.starts_at}<br /><span className="muted">s.d. {exam.ends_at}</span></td>
                    <td>{exam.duration_minutes} mnt</td>
                    <td>{exam.question_count}</td>
                    <td>{exam.published ? <Badge kind="ok">publish</Badge> : <Badge kind="">draf</Badge>}</td>
                    <td>
                      <button className="btn small ghost" disabled={busy}
                        onClick={(e) => { e.stopPropagation(); run(() => api(`/cbt/exams/${exam.id}/publish`, { method: "POST", body: { published: !exam.published } }), exam.published ? "Ujian di-unpublish." : "Ujian dipublish."); }}>
                        {exam.published ? "Unpublish" : "Publish"}
                      </button>
                    </td>
                  </tr>
                ))}
                {(exams.data?.items ?? []).length === 0 ? <tr><td colSpan={6} className="muted">Belum ada ujian.</td></tr> : null}
              </tbody>
            </table>
            <form onSubmit={(e) => { e.preventDefault(); run(() => api(`/cbt/teaching-assignments/${assignmentId}/exams`, { method: "POST", body: examForm }), "Ujian dibuat (peserta kelas otomatis ditambahkan).").then(() => setExamForm({ ...examForm, title: "" })); }} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
              <Field label="Judul"><input value={examForm.title} onChange={(e) => setExamForm({ ...examForm, title: e.target.value })} required /></Field>
              <Field label="Mulai"><input type="datetime-local" value={examForm.starts_at} onChange={(e) => setExamForm({ ...examForm, starts_at: e.target.value })} required /></Field>
              <Field label="Selesai"><input type="datetime-local" value={examForm.ends_at} onChange={(e) => setExamForm({ ...examForm, ends_at: e.target.value })} required /></Field>
              <Field label="Durasi (menit)"><input type="number" min={1} value={examForm.duration_minutes} onChange={(e) => setExamForm({ ...examForm, duration_minutes: Number(e.target.value) })} /></Field>
              <button className="btn" disabled={busy}>Buat ujian</button>
            </form>
          </Panel>

          {selectedExam ? (
            <>
              <Panel title="Bank soal">
                <table>
                  <thead><tr><th>#</th><th>Soal</th><th>Jenis</th><th>Poin</th><th></th></tr></thead>
                  <tbody>
                    {(questions.data?.items ?? []).map((q) => (
                      <tr key={q.id}>
                        <td>{q.order_no}</td><td>{q.question}</td>
                        <td>{q.kind === "multiple_choice" ? "PG" : "Esai"}</td><td>{q.points}</td>
                        <td><button className="btn small ghost" onClick={() => run(() => api(`/cbt/questions/${q.id}`, { method: "DELETE" }), "Soal dihapus.")}>Hapus</button></td>
                      </tr>
                    ))}
                    {(questions.data?.items ?? []).length === 0 ? <tr><td colSpan={5} className="muted">Belum ada soal.</td></tr> : null}
                  </tbody>
                </table>
                <form onSubmit={addQuestion} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
                  <Field label="Jenis">
                    <select value={questionForm.kind} onChange={(e) => setQuestionForm({ ...questionForm, kind: e.target.value })}>
                      <option value="multiple_choice">Pilihan Ganda</option>
                      <option value="essay">Esai</option>
                    </select>
                  </Field>
                  <Field label="Pertanyaan"><input value={questionForm.question} onChange={(e) => setQuestionForm({ ...questionForm, question: e.target.value })} required /></Field>
                  {questionForm.kind === "multiple_choice" ? (
                    <>
                      <Field label="Opsi (pisah koma)"><input value={questionForm.options} onChange={(e) => setQuestionForm({ ...questionForm, options: e.target.value })} /></Field>
                      <Field label="Kunci"><input value={questionForm.answer_key} onChange={(e) => setQuestionForm({ ...questionForm, answer_key: e.target.value })} required /></Field>
                    </>
                  ) : null}
                  <Field label="Poin"><input type="number" min={0.5} step="0.5" value={questionForm.points} onChange={(e) => setQuestionForm({ ...questionForm, points: Number(e.target.value) })} /></Field>
                  <button className="btn" disabled={busy}>Tambah soal</button>
                </form>
              </Panel>

              <Panel title="Peserta & skor">
                <table>
                  <thead><tr><th>Nama</th><th>Status</th><th>PG</th><th>Esai</th><th>Akhir</th><th>Nilai esai</th></tr></thead>
                  <tbody>
                    {(participants.data?.items ?? []).map((p) => (
                      <tr key={p.id}>
                        <td>{p.full_name}</td>
                        <td>{p.status}</td>
                        <td>{p.mcq_score}</td>
                        <td>{p.essay_score || "—"}</td>
                        <td><strong>{p.final_score || "—"}</strong></td>
                        <td>
                          {p.status === "submitted" || p.status === "graded" ? (
                            <EssayGrader
                              examId={selectedExam}
                              participantId={p.id}
                              questions={(questions.data?.items ?? []).filter((q) => q.kind === "essay")}
                              onDone={() => participants.reload()}
                              onError={(message) => setStatus({ kind: "error", text: message })}
                            />
                          ) : null}
                        </td>
                      </tr>
                    ))}
                    {(participants.data?.items ?? []).length === 0 ? <tr><td colSpan={6} className="muted">Belum ada peserta.</td></tr> : null}
                  </tbody>
                </table>
              </Panel>
            </>
          ) : null}
        </>
      ) : null}

      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </>
  );
}

export default function CbtPage() {
  return (
    <RequireAuth>
      <Shell title="CBT" subtitle="Ujian online berbasis komputer">
        <CbtPanel />
      </Shell>
    </RequireAuth>
  );
}
