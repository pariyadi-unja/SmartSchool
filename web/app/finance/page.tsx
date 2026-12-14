"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Invoice = {
  id: string;
  nis: string;
  full_name: string;
  title: string;
  amount: number;
  paid_total: number;
  due_date: string | null;
  status: string;
};
type Student = { id: string; nis: string; full_name: string };
type ClassGroup = { id: string; name: string };

function FinancePanel() {
  const [statusFilter, setStatusFilter] = useState("");
  const invoices = useData<{ items: Invoice[] }>(
    () => api(`/invoices?status=${statusFilter}`),
    statusFilter,
  );
  const students = useData<{ items: Student[] }>(() => api("/students"), "");
  const groups = useData<{ items: ClassGroup[] }>(() => api("/class-groups"), "");

  const [invForm, setInvForm] = useState({ class_group_id: "", title: "SPP", amount: "", due_date: "" });
  const [payForm, setPayForm] = useState<Record<string, string>>({});
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const createInvoices = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      const result = await api<{ invoices: number }>("/invoices", {
        method: "POST",
        body: {
          class_group_id: invForm.class_group_id,
          title: invForm.title,
          amount: Number(invForm.amount),
          due_date: invForm.due_date,
        },
      });
      setNotice({ kind: "ok", text: `${result.invoices} tagihan diterbitkan.` });
      setInvForm({ ...invForm, title: "SPP", amount: "" });
      invoices.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const pay = async (invoice: Invoice) => {
    const amount = payForm[invoice.id];
    if (!amount) return;
    setNotice(null);
    try {
      await api(`/invoices/${invoice.id}/payments`, {
        method: "POST",
        body: { amount: Number(amount), method: "tunai" },
      });
      setNotice({ kind: "ok", text: `Pembayaran ${invoice.full_name} dicatat.` });
      setPayForm({ ...payForm, [invoice.id]: "" });
      invoices.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <>
      <Panel title="Terbitkan tagihan (bulk per rombel)">
        <form onSubmit={createInvoices} className="formGrid">
          <Field label="Rombel">
            <select value={invForm.class_group_id} onChange={(e) => setInvForm({ ...invForm, class_group_id: e.target.value })} required>
              <option value="">Pilih…</option>
              {(groups.data?.items ?? []).map((group) => <option key={group.id} value={group.id}>{group.name}</option>)}
            </select>
          </Field>
          <Field label="Keterangan (mis. SPP Januari 2027)">
            <input value={invForm.title} onChange={(e) => setInvForm({ ...invForm, title: e.target.value })} required />
          </Field>
          <Field label="Nominal (Rp)">
            <input type="number" min={1} value={invForm.amount} onChange={(e) => setInvForm({ ...invForm, amount: e.target.value })} required />
          </Field>
          <Field label="Jatuh tempo"><input type="date" value={invForm.due_date} onChange={(e) => setInvForm({ ...invForm, due_date: e.target.value })} /></Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Terbitkan"}</button>
        </form>
      </Panel>

      <Panel title="Tagihan">
        <div className="formGrid" style={{ marginBottom: "1rem" }}>
          <Field label="Status">
            <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
              <option value="">Semua</option><option value="unpaid">Belum bayar</option>
              <option value="paid">Lunas</option><option value="cancel">Batal</option>
            </select>
          </Field>
        </div>
        {invoices.loading ? <p className="muted">Memuat…</p> : invoices.error ? <Notice kind="error">{invoices.error}</Notice> : (
          <table>
            <thead><tr><th>Siswa</th><th>Keterangan</th><th>Nominal</th><th>Terbayar</th><th>Status</th><th>Bayar</th></tr></thead>
            <tbody>
              {invoices.data!.items.map((invoice) => (
                <tr key={invoice.id}>
                  <td>{invoice.full_name}<br /><span className="muted">{invoice.nis}</span></td>
                  <td>{invoice.title}{invoice.due_date ? <><br /><span className="muted">jatuh tempo {invoice.due_date}</span></> : null}</td>
                  <td>Rp{invoice.amount.toLocaleString("id-ID")}</td>
                  <td>Rp{invoice.paid_total.toLocaleString("id-ID")}</td>
                  <td>{invoice.status === "paid" ? <Badge kind="ok">lunas</Badge> : invoice.status === "cancel" ? <Badge kind="bad">batal</Badge> : <Badge kind="warn">belum</Badge>}</td>
                  <td>
                    {invoice.status === "unpaid" ? (
                      <div style={{ display: "flex", gap: 4 }}>
                        <input placeholder="Rp" type="number" min={1} style={{ width: 100 }}
                          value={payForm[invoice.id] ?? ""}
                          onChange={(e) => setPayForm({ ...payForm, [invoice.id]: e.target.value })} />
                        <button className="btn small" onClick={() => pay(invoice)}>Bayar</button>
                      </div>
                    ) : null}
                  </td>
                </tr>
              ))}
              {invoices.data!.items.length === 0 ? <tr><td colSpan={6} className="muted">Belum ada tagihan.</td></tr> : null}
            </tbody>
          </table>
        )}
        {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
      </Panel>
    </>
  );
}

export default function FinancePage() {
  return (
    <RequireAuth>
      <Shell title="Keuangan" subtitle="Tagihan & pembayaran (SPP, seragam, kegiatan)">
        <FinancePanel />
      </Shell>
    </RequireAuth>
  );
}
