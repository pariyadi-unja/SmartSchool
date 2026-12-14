"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Ekskul = { id: string; name: string; coach: string; schedule_note: string; member_count: number };
type Member = { student_id: string; nis: string; full_name: string };
type Student = { id: string; nis: string; full_name: string };
type AttRow = { student_id: string; full_name: string; meeting_date: string; status: string };

const STATUS = [
  { code: "present", label: "H" },
  { code: "permission", label: "I" },
  { code: "absent", label: "A" },
];

function EkskulPanel() {
  const list = useData<{ items: Ekskul[] }>(() => api("/extracurriculars"), "");
  const students = useData<{ items: Student[] }>(() => api("/students"), "");
  const [selected, setSelected] = useState("");
  const members = useData<{ items: Member[] }>(
    () => (selected ? api(`/extracurriculars/${selected}/members`) : Promise.resolve({ items: [] })),
    selected,
  );
  const attendance = useData<{ items: AttRow[] }>(
    () => (selected ? api(`/extracurriculars/${selected}/attendance`) : Promise.resolve({ items: [] })),
    selected,
  );

  const [form, setForm] = useState({ name: "", coach_teacher_id: "", schedule_note: "" });
  const [memberId, setMemberId] = useState("");
  const [meeting, setMeeting] = useState(todayISO());
  const [marks, setMarks] = useState<Record<string, string>>({});
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/extracurriculars", { method: "POST", body: form });
      setForm({ name: "", coach_teacher_id: "", schedule_note: "" });
      setNotice({ kind: "ok", text: "Ekskul dibuat." });
      list.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const addMember = async () => {
    if (!memberId) return;
    setNotice(null);
    try {
      await api(`/extracurriculars/${selected}/members`, { method: "POST", body: { student_id: memberId } });
      setMemberId("");
      members.reload();
      list.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  const saveAttendance = async () => {
    const entries = members.data!.items
      .filter((m) => marks[m.student_id])
      .map((m) => ({ student_id: m.student_id, status: marks[m.student_id] }));
    if (entries.length === 0) {
      setNotice({ kind: "error", text: "Tandai minimal satu anggota." });
      return;
    }
    try {
      const result = await api<{ records: number }>(`/extracurriculars/${selected}/attendance`, {
        method: "POST",
        body: { meeting_date: meeting, entries },
      });
      setNotice({ kind: "ok", text: `${result.records} presensi ekskul tersimpan.` });
      setMarks({});
      attendance.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <>
      <Panel title="Kegiatan ekstrakurikuler">
        {list.loading ? <p className="muted">Memuat…</p> : list.error ? <Notice kind="error">{list.error}</Notice> : (
          <table>
            <thead><tr><th>Nama</th><th>Pembina</th><th>Jadwal</th><th>Anggota</th><th></th></tr></thead>
            <tbody>
              {list.data!.items.map((e) => (
                <tr key={e.id} style={{ background: e.id === selected ? "var(--primary-soft)" : undefined }}>
                  <td>{e.name}</td><td>{e.coach || "—"}</td><td className="muted">{e.schedule_note || "—"}</td>
                  <td>{e.member_count}</td>
                  <td><button className="btn small ghost" onClick={() => { setSelected(e.id); setMarks({}); }}>Kelola</button></td>
                </tr>
              ))}
              {list.data!.items.length === 0 ? <tr><td colSpan={5} className="muted">Belum ada ekskul.</td></tr> : null}
            </tbody>
          </table>
        )}
        <form onSubmit={create} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
          <Field label="Nama ekskul"><input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required /></Field>
          <Field label="Jadwal"><input value={form.schedule_note} onChange={(e) => setForm({ ...form, schedule_note: e.target.value })} placeholder="mis. Jumat 14.00" /></Field>
          <button className="btn" disabled={busy}>Tambah ekskul</button>
        </form>
      </Panel>

      {selected ? (
        <Panel title="Anggota & presensi">
          <div className="formGrid" style={{ marginBottom: "1rem" }}>
            <Field label="Tambah anggota">
              <select value={memberId} onChange={(e) => setMemberId(e.target.value)}>
                <option value="">Pilih siswa…</option>
                {(students.data?.items ?? []).map((s) => (
                  <option key={s.id} value={s.id}>{s.nis} · {s.full_name}</option>
                ))}
              </select>
            </Field>
            <button className="btn ghost" onClick={addMember} disabled={!memberId}>Tambahkan</button>
            <Field label="Tanggal pertemuan"><input type="date" value={meeting} onChange={(e) => setMeeting(e.target.value)} /></Field>
            <button className="btn" onClick={saveAttendance}>Simpan presensi</button>
          </div>
          <table>
            <thead><tr><th>Nama</th><th>NIS</th><th>Tandai</th></tr></thead>
            <tbody>
              {(members.data?.items ?? []).map((m) => (
                <tr key={m.student_id}>
                  <td>{m.full_name}</td><td className="muted">{m.nis}</td>
                  <td>
                    <div className="attendBtns">
                      {STATUS.map((s) => (
                        <button key={s.code} className={`btn small ghost${marks[m.student_id] === s.code ? " active" : ""}`}
                          onClick={() => setMarks({ ...marks, [m.student_id]: s.code })}>{s.label}</button>
                      ))}
                    </div>
                  </td>
                </tr>
              ))}
              {(members.data?.items ?? []).length === 0 ? <tr><td colSpan={3} className="muted">Belum ada anggota.</td></tr> : null}
            </tbody>
          </table>

          {(attendance.data?.items ?? []).length > 0 ? (
            <>
              <p className="muted" style={{ marginTop: "1rem", marginBottom: "0.4rem" }}>Riwayat bulan ini</p>
              <table>
                <thead><tr><th>Tanggal</th><th>Nama</th><th>Status</th></tr></thead>
                <tbody>
                  {attendance.data!.items.slice(0, 20).map((row, index) => (
                    <tr key={index}>
                      <td>{row.meeting_date}</td><td>{row.full_name}</td>
                      <td><Badge kind={row.status === "present" ? "ok" : row.status === "permission" ? "warn" : "bad"}>{row.status}</Badge></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </>
          ) : null}
          {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
        </Panel>
      ) : null}
    </>
  );
}

export default function ExtracurricularPage() {
  return (
    <RequireAuth>
      <Shell title="Ekstrakurikuler" subtitle="Kegiatan, anggota, dan presensi ekskul">
        <EkskulPanel />
      </Shell>
    </RequireAuth>
  );
}
