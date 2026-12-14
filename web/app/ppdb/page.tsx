"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Registrant = {
  id: string;
  registration_number: string;
  full_name: string;
  parent_name: string;
  phone: string;
  target_grade: number;
  status: string;
};

const STATUS_BADGE: Record<string, string> = {
  baru: "", diverifikasi: "info", lulus: "ok", tidak_lulus: "bad", daftar_ulang: "ok",
};

const ACTIONS: { status: string; label: string }[] = [
  { status: "diverifikasi", label: "Verifikasi" },
  { status: "lulus", label: "Luluskan" },
  { status: "tidak_lulus", label: "Tidak lulus" },
  { status: "daftar_ulang", label: "Daftar ulang" },
];

function PpdbPanel() {
  const [status, setStatus] = useState("");
  const registrants = useData<{ items: Registrant[] }>(
    () => api(`/ppdb?status=${status}`),
    status,
  );
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);

  const act = async (id: string, next: string) => {
    setNotice(null);
    try {
      if (next === "daftar_ulang") {
        await api(`/ppdb/${id}/onboard`, { method: "POST", body: {} });
        setNotice({ kind: "ok", text: "Siswa + akun login dibuat (password = no. HP orang tua)." });
      } else {
        await api(`/ppdb/${id}/status`, { method: "PATCH", body: { status: next } });
        setNotice({ kind: "ok", text: `Status diubah ke ${next}.` });
      }
      registrants.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <Panel title="Pendaftar PPDB">
      <div className="formGrid" style={{ marginBottom: "1rem" }}>
        <Field label="Filter status">
          <select value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="">Semua</option>
            <option value="baru">Baru</option>
            <option value="diverifikasi">Diverifikasi</option>
            <option value="lulus">Lulus</option>
            <option value="tidak_lulus">Tidak lulus</option>
            <option value="daftar_ulang">Daftar ulang</option>
          </select>
        </Field>
      </div>

      {registrants.loading ? <p className="muted">Memuat…</p> : registrants.error ? <Notice kind="error">{registrants.error}</Notice> : (
        <table>
          <thead><tr><th>No. Reg</th><th>Nama</th><th>Orang tua</th><th>Status</th><th>Aksi</th></tr></thead>
          <tbody>
            {registrants.data!.items.map((registrant) => (
              <tr key={registrant.id}>
                <td className="muted">{registrant.registration_number}</td>
                <td>{registrant.full_name}<br /><span className="muted">target kelas {registrant.target_grade}</span></td>
                <td>{registrant.parent_name}<br /><span className="muted">{registrant.phone}</span></td>
                <td><Badge kind={STATUS_BADGE[registrant.status]}>{registrant.status}</Badge></td>
                <td style={{ whiteSpace: "nowrap" }}>
                  {ACTIONS.filter((a) => a.status !== registrant.status).map((a) => (
                    <button key={a.status} className="btn small ghost" style={{ marginRight: 4 }}
                      onClick={() => act(registrant.id, a.status)}>{a.label}</button>
                  ))}
                </td>
              </tr>
            ))}
            {registrants.data!.items.length === 0 ? <tr><td colSpan={5} className="muted">Belum ada pendaftar.</td></tr> : null}
          </tbody>
        </table>
      )}
      {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
    </Panel>
  );
}

export default function PpdbPage() {
  return (
    <RequireAuth>
      <Shell title="PPDB" subtitle="Penerimaan peserta didik baru — endpoint publik: POST /api/v1/ppdb/register">
        <PpdbPanel />
      </Shell>
    </RequireAuth>
  );
}
