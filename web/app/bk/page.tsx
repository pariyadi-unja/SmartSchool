"use client";

import { useState } from "react";
import { RequireAuth, useAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type CounselingRecord = { id: string; nis: string; full_name: string; counselor: string; session_date: string; category: string; summary: string; follow_up: string | null };
type PointRecord = { id: string; nis: string; full_name: string; kind: string; category: string; points: number; event_date: string };
type Student = { id: string; nis: string; full_name: string };

function BkPanel() {
  const { can } = useAuth();
  const students = useData<{ items: Student[] }>(() => api("/students"), "");
  const [studentId, setStudentId] = useState("");

  const counseling = useData<{ items: CounselingRecord[] }>(
    () => api(`/bk/counseling${studentId ? `?student_id=${studentId}` : ""}`),
    studentId + "|c",
  );
  const points = useData<{ items: PointRecord[] }>(
    () => api(`/bk/points${studentId ? `?student_id=${studentId}` : ""}`),
    studentId + "|p",
  );
  const totals = useData<{ violations: number; rewards: number }>(
    () => (studentId ? api(`/bk/points/totals?student_id=${studentId}`) : Promise.resolve({ violations: 0, rewards: 0 })),
    studentId + "|t",
  );

  const [counselForm, setCounselForm] = useState({ student_id: "", session_date: todayISO(), category: "pribadi", summary: "", follow_up: "" });
  const [pointForm, setPointForm] = useState({ student_id: "", kind: "pelanggaran", category: "", points: 5, description: "", event_date: todayISO() });
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const addCounseling = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/bk/counseling", { method: "POST", body: counselForm });
      setNotice({ kind: "ok", text: "Catatan konseling tersimpan (rahasia)." });
      setCounselForm({ ...counselForm, summary: "", follow_up: "" });
      counseling.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const addPoint = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/bk/points", { method: "POST", body: pointForm });
      setNotice({ kind: "ok", text: "Poin dicatat." });
      setPointForm({ ...pointForm, category: "", description: "" });
      points.reload();
      totals.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Panel title="Filter siswa">
        <div className="formGrid">
          <Field label="Siswa (opsional)">
            <select value={studentId} onChange={(e) => setStudentId(e.target.value)}>
              <option value="">Semua siswa</option>
              {(students.data?.items ?? []).map((student) => (
                <option key={student.id} value={student.id}>{student.nis} · {student.full_name}</option>
              ))}
            </select>
          </Field>
          {studentId ? (
            <Field label="Total poin">
              <p style={{ margin: 0 }}>
                <Badge kind="bad">pelanggaran {totals.data?.violations ?? 0}</Badge>{" "}
                <Badge kind="ok">penghargaan {totals.data?.rewards ?? 0}</Badge>
              </p>
            </Field>
          ) : null}
        </div>
      </Panel>

      {can(["superadmin", "bk"]) ? (
        <Panel title="Catatan konseling (rahasia)">
          {counseling.loading ? <p className="muted">Memuat…</p> : counseling.error ? <Notice kind="error">{counseling.error}</Notice> : (
            <table>
              <thead><tr><th>Tanggal</th><th>Siswa</th><th>Kategori</th><th>Ringkasan</th><th>Tindak lanjut</th></tr></thead>
              <tbody>
                {(counseling.data?.items ?? []).map((record) => (
                  <tr key={record.id}>
                    <td>{record.session_date}</td>
                    <td>{record.full_name}<br /><span className="muted">{record.counselor}</span></td>
                    <td>{record.category}</td>
                    <td>{record.summary}</td>
                    <td className="muted">{record.follow_up || "—"}</td>
                  </tr>
                ))}
                {(counseling.data?.items ?? []).length === 0 ? <tr><td colSpan={5} className="muted">Belum ada catatan.</td></tr> : null}
              </tbody>
            </table>
          )}
          <form onSubmit={addCounseling} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
            <Field label="Siswa">
              <select value={counselForm.student_id} onChange={(e) => setCounselForm({ ...counselForm, student_id: e.target.value })} required>
                <option value="">Pilih…</option>
                {(students.data?.items ?? []).map((student) => (
                  <option key={student.id} value={student.id}>{student.nis} · {student.full_name}</option>
                ))}
              </select>
            </Field>
            <Field label="Tanggal"><input type="date" value={counselForm.session_date} onChange={(e) => setCounselForm({ ...counselForm, session_date: e.target.value })} /></Field>
            <Field label="Kategori">
              <select value={counselForm.category} onChange={(e) => setCounselForm({ ...counselForm, category: e.target.value })}>
                <option value="pribadi">Pribadi</option><option value="sosial">Sosial</option>
                <option value="belajar">Belajar</option><option value="karier">Karier</option>
              </select>
            </Field>
            <Field label="Ringkasan"><input value={counselForm.summary} onChange={(e) => setCounselForm({ ...counselForm, summary: e.target.value })} required /></Field>
            <Field label="Tindak lanjut"><input value={counselForm.follow_up} onChange={(e) => setCounselForm({ ...counselForm, follow_up: e.target.value })} /></Field>
            <button className="btn" disabled={busy}>Simpan</button>
          </form>
        </Panel>
      ) : null}

      <Panel title="Poin pelanggaran & penghargaan">
        {points.loading ? <p className="muted">Memuat…</p> : points.error ? <Notice kind="error">{points.error}</Notice> : (
          <table>
            <thead><tr><th>Tanggal</th><th>Siswa</th><th>Jenis</th><th>Kategori</th><th>Poin</th></tr></thead>
            <tbody>
              {(points.data?.items ?? []).map((record) => (
                <tr key={record.id}>
                  <td>{record.event_date}</td>
                  <td>{record.full_name}</td>
                  <td>{record.kind === "pelanggaran" ? <Badge kind="bad">pelanggaran</Badge> : <Badge kind="ok">penghargaan</Badge>}</td>
                  <td>{record.category}</td>
                  <td>{record.points}</td>
                </tr>
              ))}
              {(points.data?.items ?? []).length === 0 ? <tr><td colSpan={5} className="muted">Belum ada poin.</td></tr> : null}
            </tbody>
          </table>
        )}
        <form onSubmit={addPoint} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
          <Field label="Siswa">
            <select value={pointForm.student_id} onChange={(e) => setPointForm({ ...pointForm, student_id: e.target.value })} required>
              <option value="">Pilih…</option>
              {(students.data?.items ?? []).map((student) => (
                <option key={student.id} value={student.id}>{student.nis} · {student.full_name}</option>
              ))}
            </select>
          </Field>
          <Field label="Jenis">
            <select value={pointForm.kind} onChange={(e) => setPointForm({ ...pointForm, kind: e.target.value })}>
              <option value="pelanggaran">Pelanggaran</option>
              <option value="penghargaan">Penghargaan</option>
            </select>
          </Field>
          <Field label="Kategori"><input value={pointForm.category} onChange={(e) => setPointForm({ ...pointForm, category: e.target.value })} required /></Field>
          <Field label="Poin"><input type="number" min={1} value={pointForm.points} onChange={(e) => setPointForm({ ...pointForm, points: Number(e.target.value) })} /></Field>
          <Field label="Keterangan"><input value={pointForm.description} onChange={(e) => setPointForm({ ...pointForm, description: e.target.value })} /></Field>
          <button className="btn" disabled={busy}>Catat</button>
        </form>
      </Panel>

      {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
    </>
  );
}

export default function BkPage() {
  return (
    <RequireAuth>
      <Shell title="Kesiswaan (BK)" subtitle="Konseling rahasia & poin tata tertib">
        <BkPanel />
      </Shell>
    </RequireAuth>
  );
}
