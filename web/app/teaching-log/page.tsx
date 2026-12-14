"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Assignment = { id: string; subject_name: string; class_name: string; teacher_name: string };
type Doc = { id: string; kind: string; title: string; doc_date: string; content: string; created_at: string };

function TeachingLogPanel() {
  const assignments = useData<{ items: Assignment[] }>(() => api("/teaching-assignments"), "");
  const [assignmentId, setAssignmentId] = useState("");
  const [kind, setKind] = useState("rpp");
  const docs = useData<{ items: Doc[] }>(
    () => (assignmentId ? api(`/lms/teaching-assignments/${assignmentId}/documents?kind=${kind}`) : Promise.resolve({ items: [] })),
    assignmentId + "|" + kind,
  );
  const [form, setForm] = useState({ title: "", doc_date: todayISO(), content: "" });
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api(`/lms/teaching-assignments/${assignmentId}/documents`, {
        method: "POST",
        body: { ...form, kind },
      });
      setForm({ title: "", doc_date: todayISO(), content: "" });
      setNotice({ kind: "ok", text: kind === "rpp" ? "RPP tersimpan." : "Jurnal mengajar tersimpan." });
      docs.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const remove = async (id: string) => {
    try {
      await api(`/lms/documents/${id}`, { method: "DELETE" });
      docs.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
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
          <Field label="Jenis dokumen">
            <select value={kind} onChange={(e) => setKind(e.target.value)}>
              <option value="rpp">RPP</option>
              <option value="jurnal">Jurnal Mengajar</option>
            </select>
          </Field>
        </div>
      </Panel>

      {assignmentId ? (
        <Panel title={kind === "rpp" ? "Rencana Pelaksanaan Pembelajaran" : "Jurnal Mengajar"}>
          {docs.loading ? <p className="muted">Memuat…</p> : docs.error ? <Notice kind="error">{docs.error}</Notice> : (
            <table>
              <thead><tr><th>Tanggal</th><th>Judul</th><th>Isi</th><th></th></tr></thead>
              <tbody>
                {docs.data!.items.map((doc) => (
                  <tr key={doc.id}>
                    <td>{doc.doc_date || "—"}</td>
                    <td>{doc.title}</td>
                    <td className="muted" style={{ maxWidth: 320 }}>{doc.content || "—"}</td>
                    <td><button className="btn small ghost" onClick={() => remove(doc.id)}>Hapus</button></td>
                  </tr>
                ))}
                {docs.data!.items.length === 0 ? <tr><td colSpan={4} className="muted">Belum ada dokumen.</td></tr> : null}
              </tbody>
            </table>
          )}
          <form onSubmit={create} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
            <Field label="Judul / topik"><input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} required /></Field>
            <Field label="Tanggal"><input type="date" value={form.doc_date} onChange={(e) => setForm({ ...form, doc_date: e.target.value })} /></Field>
            <Field label="Ringkasan / kegiatan"><input value={form.content} onChange={(e) => setForm({ ...form, content: e.target.value })} /></Field>
            <button className="btn" disabled={busy}>{busy ? "…" : `Tambah ${kind === "rpp" ? "RPP" : "jurnal"}`}</button>
          </form>
          {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
        </Panel>
      ) : null}
      <p className="muted" style={{ fontSize: "0.78rem" }}>
        <Badge kind="info">Tips</Badge> Jurnal mengajar harian membantu supervisi kepala sekolah — catat topik yang benar-benar diajarkan.
      </p>
    </>
  );
}

export default function TeachingLogPage() {
  return (
    <RequireAuth>
      <Shell title="RPP & Jurnal Guru" subtitle="Dokumen perencanaan dan catatan mengajar">
        <TeachingLogPanel />
      </Shell>
    </RequireAuth>
  );
}
