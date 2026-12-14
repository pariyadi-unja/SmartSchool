"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Record = {
  student_id: string;
  nis: string;
  full_name: string;
  status: "" | "present" | "permission" | "sick" | "absent";
  method: string;
};

type SessionDetail = {
  session: { id: string; session_date: string; recorded_count: number };
  roster: Record[];
};

const STATUSES = [
  { code: "present", label: "H" },
  { code: "permission", label: "I" },
  { code: "sick", label: "S" },
  { code: "absent", label: "A" },
] as const;

function AttendancePanel() {
  const groups = useData<{ items: { id: string; name: string }[] }>(() => api("/class-groups"), "");
  const [classId, setClassId] = useState("");
  const [date, setDate] = useState(todayISO());

  const [session, setSession] = useState<SessionDetail | null>(null);
  const [roster, setRoster] = useState<Record[]>([]);
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const openSession = async () => {
    if (!classId) return;
    setBusy(true);
    setStatus(null);
    try {
      const result = await api<{ session: { id: string } }>("/attendance/sessions", {
        method: "POST",
        body: { class_group_id: classId, date },
      });
      const detail = await api<SessionDetail>(`/attendance/sessions/${result.session.id}`);
      setSession(detail);
      setRoster(detail.roster);
      setStatus({ kind: "ok", text: `Sesi ${detail.session.session_date} terbuka.` });
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const setStatusFor = (studentId: string, code: string) => {
    setRoster((prev) => prev.map((r) => (r.student_id === studentId ? { ...r, status: code as Record["status"] } : r)));
  };

  const saveBulk = async () => {
    if (!session) return;
    const entries = roster
      .filter((r) => r.status !== "")
      .map((r) => ({ student_id: r.student_id, status: r.status }));
    if (entries.length === 0) {
      setStatus({ kind: "error", text: "Tandai minimal satu siswa." });
      return;
    }
    setBusy(true);
    setStatus(null);
    try {
      const result = await api<{ records: number }>(`/attendance/sessions/${session.session.id}/records/bulk`, {
        method: "POST",
        body: { entries },
      });
      setStatus({ kind: "ok", text: `${result.records} presensi tersimpan.` });
      const detail = await api<SessionDetail>(`/attendance/sessions/${session.session.id}`);
      setSession(detail);
      setRoster(detail.roster);
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const markAllPresent = () => {
    setRoster((prev) => prev.map((r) => ({ ...r, status: "present" })));
  };

  const counts = STATUSES.map((s) => ({
    ...s,
    count: roster.filter((r) => r.status === s.code).length,
  }));

  return (
    <>
      <Panel title="Buka sesi absensi">
        <div className="formGrid">
          <Field label="Rombel">
            <select value={classId} onChange={(e) => setClassId(e.target.value)}>
              <option value="">Pilih rombel…</option>
              {(groups.data?.items ?? []).map((group) => (
                <option key={group.id} value={group.id}>{group.name}</option>
              ))}
            </select>
          </Field>
          <Field label="Tanggal">
            <input type="date" value={date} onChange={(e) => setDate(e.target.value)} />
          </Field>
          <button className="btn" onClick={openSession} disabled={busy || !classId}>
            {busy ? "…" : "Buka sesi"}
          </button>
        </div>
        {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
      </Panel>

      {session ? (
        <Panel
          title={`Absensi ${session.session.session_date} — ${roster.length} siswa`}
          actions={<button className="btn small" onClick={markAllPresent}>Semua hadir</button>}
        >
          <table>
            <thead>
              <tr><th>NIS</th><th>Nama</th><th>Status tersimpan</th><th>Metode</th><th>Tandai</th></tr>
            </thead>
            <tbody>
              {roster.map((record) => (
                <tr key={record.student_id}>
                  <td>{record.nis}</td>
                  <td>{record.full_name}</td>
                  <td>{record.status === "" ? <span className="muted">belum</span> : record.status}</td>
                  <td className="muted">{record.method || "—"}</td>
                  <td>
                    <div className="attendBtns">
                      {STATUSES.map((s) => (
                        <button
                          key={s.code}
                          className={`btn small ghost ${record.status === s.code ? "active" : ""}`}
                          onClick={() => setStatusFor(record.student_id, s.code)}
                          title={s.code}
                        >
                          {s.label}
                        </button>
                      ))}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>

          <div style={{ display: "flex", alignItems: "center", gap: "1rem", marginTop: "1rem", flexWrap: "wrap" }}>
            <p className="muted" style={{ margin: 0, fontSize: "0.8rem" }}>
              {counts.map((c) => `${c.label}: ${c.count}`).join(" · ")}
            </p>
            <button className="btn" onClick={saveBulk} disabled={busy}>Simpan presensi</button>
          </div>
        </Panel>
      ) : null}
    </>
  );
}

export default function AttendancePage() {
  return (
    <RequireAuth>
      <Shell title="Absensi Harian" subtitle="Input presensi per rombel">
        <AttendancePanel />
      </Shell>
    </RequireAuth>
  );
}
