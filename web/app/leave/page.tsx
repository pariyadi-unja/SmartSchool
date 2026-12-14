"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Leave = {
  id: string;
  student_id: string;
  nis: string;
  full_name: string;
  kind: string;
  starts_on: string;
  ends_on: string;
  reason: string | null;
  status: string;
  created_at: string;
};
type Student = { id: string; nis: string; full_name: string };

const STATUS_BADGE: Record<string, string> = { pending: "warn", approved: "ok", rejected: "bad" };

function LeavePanel() {
  const [statusFilter, setStatusFilter] = useState("");
  const leaves = useData<{ items: Leave[] }>(
    () => api(`/leave-requests${statusFilter ? `?status=${statusFilter}` : ""}`),
    statusFilter,
  );
  const students = useData<{ items: Student[] }>(() => api("/students"), "");
  const [form, setForm] = useState({ student_id: "", kind: "izin", starts_on: todayISO(), ends_on: todayISO(), reason: "" });
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/leave-requests", { method: "POST", body: form });
      setNotice({ kind: "ok", text: "Pengajuan izin dibuat." });
      setForm({ ...form, reason: "" });
      leaves.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const decide = async (id: string, status: "approved" | "rejected") => {
    setNotice(null);
    try {
      const result = await api<{ records_applied: number }>(`/leave-requests/${id}/decide`, {
        method: "PATCH",
        body: { status },
      });
      setNotice({
        kind: "ok",
        text: status === "approved"
          ? `Disetujui — ${result.records_applied} catatan presensi izin diterapkan.`
          : "Pengajuan ditolak.",
      });
      leaves.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <>
      <Panel title="Pengajuan izin & sakit">
        <div className="formGrid" style={{ marginBottom: "1rem" }}>
          <Field label="Status">
            <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
              <option value="">Semua</option><option value="pending">Menunggu</option>
              <option value="approved">Disetujui</option><option value="rejected">Ditolak</option>
            </select>
          </Field>
        </div>
        {leaves.loading ? <p className="muted">Memuat…</p> : leaves.error ? <Notice kind="error">{leaves.error}</Notice> : (
          <table>
            <thead><tr><th>Waktu</th><th>Siswa</th><th>Jenis</th><th>Rentang</th><th>Alasan</th><th>Status</th><th>Aksi</th></tr></thead>
            <tbody>
              {leaves.data!.items.map((leave) => (
                <tr key={leave.id}>
                  <td className="muted">{leave.created_at}</td>
                  <td>{leave.full_name}<br /><span className="muted">{leave.nis}</span></td>
                  <td><Badge kind={leave.kind === "sakit" ? "warn" : "info"}>{leave.kind}</Badge></td>
                  <td>{leave.starts_on}{leave.starts_on !== leave.ends_on ? ` → ${leave.ends_on}` : ""}</td>
                  <td className="muted">{leave.reason ?? "—"}</td>
                  <td><Badge kind={STATUS_BADGE[leave.status]}>{leave.status}</Badge></td>
                  <td style={{ whiteSpace: "nowrap" }}>
                    {leave.status === "pending" ? (
                      <>
                        <button className="btn small" onClick={() => decide(leave.id, "approved")}>Setujui</button>
                        <button className="btn small ghost" style={{ marginLeft: 4 }} onClick={() => decide(leave.id, "rejected")}>Tolak</button>
                      </>
                    ) : null}
                  </td>
                </tr>
              ))}
              {leaves.data!.items.length === 0 ? <tr><td colSpan={7} className="muted">Belum ada pengajuan.</td></tr> : null}
            </tbody>
          </table>
        )}
      </Panel>

      <Panel title="Ajukan izin (operator / guru)">
        <form onSubmit={create} className="formGrid">
          <Field label="Siswa">
            <select value={form.student_id} onChange={(e) => setForm({ ...form, student_id: e.target.value })} required>
              <option value="">Pilih…</option>
              {(students.data?.items ?? []).map((student) => (
                <option key={student.id} value={student.id}>{student.nis} · {student.full_name}</option>
              ))}
            </select>
          </Field>
          <Field label="Jenis">
            <select value={form.kind} onChange={(e) => setForm({ ...form, kind: e.target.value })}>
              <option value="izin">Izin</option><option value="sakit">Sakit</option>
            </select>
          </Field>
          <Field label="Mulai"><input type="date" value={form.starts_on} onChange={(e) => setForm({ ...form, starts_on: e.target.value })} required /></Field>
          <Field label="Selesai"><input type="date" value={form.ends_on} onChange={(e) => setForm({ ...form, ends_on: e.target.value })} required /></Field>
          <Field label="Alasan"><input value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} /></Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Ajukan"}</button>
        </form>
        <p className="muted" style={{ fontSize: "0.78rem", marginBottom: 0 }}>
          Saat disetujui, presensi pada rentang tanggal otomatis dicatat sebagai izin (tidak dihitung alpa).
        </p>
        {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
      </Panel>
    </>
  );
}

export default function LeavePage() {
  return (
    <RequireAuth>
      <Shell title="Perizinan" subtitle="Izin & sakit digital — tersambung ke rekap presensi">
        <LeavePanel />
      </Shell>
    </RequireAuth>
  );
}
