"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Visitor = { id: string; full_name: string; institution: string | null; purpose: string; phone: string | null; host_name: string | null; check_in: string; check_out: string | null };

function VisitorsPanel() {
  const [date, setDate] = useState(todayISO());
  const visitors = useData<{ items: Visitor[] }>(() => api(`/visitors?date=${date}`), date);
  const [form, setForm] = useState({ full_name: "", institution: "", purpose: "", phone: "", host_name: "" });
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/visitors", { method: "POST", body: form });
      setForm({ full_name: "", institution: "", purpose: "", phone: "", host_name: "" });
      setNotice({ kind: "ok", text: "Tamu tercatat." });
      visitors.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const checkout = async (id: string) => {
    try {
      await api(`/visitors/${id}/checkout`, { method: "PATCH", body: {} });
      visitors.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <>
      <Panel title={`Buku tamu — ${date}`}>
        <div className="formGrid" style={{ marginBottom: "1rem" }}>
          <Field label="Tanggal"><input type="date" value={date} onChange={(e) => setDate(e.target.value)} /></Field>
        </div>
        {visitors.loading ? <p className="muted">Memuat…</p> : visitors.error ? <Notice kind="error">{visitors.error}</Notice> : (
          <table>
            <thead><tr><th>Masuk</th><th>Nama</th><th>Asal</th><th>Keperluan</th><th>Menemui</th><th>Keluar</th><th></th></tr></thead>
            <tbody>
              {visitors.data!.items.map((v) => (
                <tr key={v.id}>
                  <td className="muted">{v.check_in.slice(-5)}</td>
                  <td>{v.full_name}<br /><span className="muted">{v.phone ?? ""}</span></td>
                  <td>{v.institution ?? "—"}</td>
                  <td>{v.purpose}</td>
                  <td>{v.host_name ?? "—"}</td>
                  <td>{v.check_out ? v.check_out.slice(-5) : <Badge kind="warn">di dalam</Badge>}</td>
                  <td>{v.check_out ? null : <button className="btn small ghost" onClick={() => checkout(v.id)}>Checkout</button>}</td>
                </tr>
              ))}
              {visitors.data!.items.length === 0 ? <tr><td colSpan={7} className="muted">Belum ada tamu.</td></tr> : null}
            </tbody>
          </table>
        )}
      </Panel>

      <Panel title="Catat tamu baru">
        <form onSubmit={submit} className="formGrid">
          <Field label="Nama tamu"><input value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} required /></Field>
          <Field label="Asal / instansi"><input value={form.institution} onChange={(e) => setForm({ ...form, institution: e.target.value })} /></Field>
          <Field label="Keperluan"><input value={form.purpose} onChange={(e) => setForm({ ...form, purpose: e.target.value })} required /></Field>
          <Field label="No. HP"><input value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} /></Field>
          <Field label="Menemui"><input value={form.host_name} onChange={(e) => setForm({ ...form, host_name: e.target.value })} /></Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Catat masuk"}</button>
        </form>
        {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
      </Panel>
    </>
  );
}

export default function VisitorsPage() {
  return (
    <RequireAuth>
      <Shell title="Buku Tamu Digital" subtitle="Pencatatan kunjungan tamu sekolah">
        <VisitorsPanel />
      </Shell>
    </RequireAuth>
  );
}
