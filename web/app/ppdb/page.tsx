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

  const quotas = useData<{ items: { target_grade: number; quota: number }[] }>(() => api("/ppdb/quotas"), "");
  const [quotaForm, setQuotaForm] = useState({ target_grade: 7, quota: 32 });
  const [busy, setBusy] = useState(false);

  const saveQuota = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/ppdb/quotas", { method: "PUT", body: quotaForm });
      setNotice({ kind: "ok", text: "Kuota disimpan." });
      quotas.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const runSelection = async (grade: number) => {
    setBusy(true);
    setNotice(null);
    try {
      const result = await api<{ selection: { accepted: number; rejected: number; quota: number } }>("/ppdb/run-selection", {
        method: "POST",
        body: { target_grade: grade },
      });
      setNotice({
        kind: "ok",
        text: `Seleksi kelas ${grade}: ${result.selection.accepted} lulus (kuota ${result.selection.quota}), ${result.selection.rejected} tidak lulus.`,
      });
      registrants.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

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
    <>
    <Panel title="Kuota & seleksi">
      <div className="formGrid" style={{ marginBottom: "1rem" }}>
        <Field label="Kelas target">
          <input type="number" min={1} max={12} value={quotaForm.target_grade}
            onChange={(e) => setQuotaForm({ ...quotaForm, target_grade: Number(e.target.value) })} />
        </Field>
        <Field label="Kuota">
          <input type="number" min={0} value={quotaForm.quota}
            onChange={(e) => setQuotaForm({ ...quotaForm, quota: Number(e.target.value) })} />
        </Field>
        <button className="btn ghost" onClick={saveQuota} disabled={busy}>Simpan kuota</button>
      </div>
      {(quotas.data?.items ?? []).length > 0 ? (
        <table>
          <thead><tr><th>Kelas</th><th>Kuota</th><th></th></tr></thead>
          <tbody>
            {quotas.data!.items.map((q) => (
              <tr key={q.target_grade}>
                <td>Kelas {q.target_grade}</td>
                <td>{q.quota}</td>
                <td><button className="btn small" onClick={() => runSelection(q.target_grade)} disabled={busy}>Jalankan seleksi</button></td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : <p className="muted" style={{ margin: 0 }}>Belum ada kuota. Atur dulu sebelum menyeleksi pendaftar berstatus diverifikasi.</p>}
    </Panel>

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
    </>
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
