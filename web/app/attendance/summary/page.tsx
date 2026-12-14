"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData } from "@/components/ui";
import { api } from "@/lib/api";

type StudentSummary = {
  student_id: string;
  nis: string;
  full_name: string;
  present: number;
  permission: number;
  sick: number;
  absent: number;
};

function SummaryPanel() {
  const groups = useData<{ items: { id: string; name: string }[] }>(() => api("/class-groups"), "");
  const [classId, setClassId] = useState("");
  const [month, setMonth] = useState(new Date().toISOString().slice(0, 7));
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState<string | null>(null);

  const shouldLoad = classId !== "" && month !== "";
  const summary = useData<{ items: StudentSummary[]; effective_days: number }>(
    async () =>
      shouldLoad
        ? api(`/attendance/summary?class_group_id=${classId}&month=${month}`)
        : { items: [], effective_days: 0 },
    classId + "|" + month,
  );

  const exportCsv = async () => {
    if (!classId) return;
    setExporting(true);
    setExportError(null);
    try {
      const accessToken = localStorage.getItem("ss_access");
      const res = await fetch(
        `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1"}/attendance/summary/export?class_group_id=${classId}&month=${month}`,
        { headers: { Authorization: `Bearer ${accessToken}` } },
      );
      if (!res.ok) throw new Error("Ekspor gagal");
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `rekap-presensi-${month}.csv`;
      link.click();
      URL.revokeObjectURL(url);
    } catch (e) {
      setExportError(e instanceof Error ? e.message : "Ekspor gagal");
    } finally {
      setExporting(false);
    }
  };

  return (
    <>
      <Panel title="Rekap bulanan">
        <div className="formGrid">
          <Field label="Rombel">
            <select value={classId} onChange={(e) => setClassId(e.target.value)}>
              <option value="">Pilih rombel…</option>
              {(groups.data?.items ?? []).map((group) => (
                <option key={group.id} value={group.id}>{group.name}</option>
              ))}
            </select>
          </Field>
          <Field label="Bulan">
            <input type="month" value={month} onChange={(e) => setMonth(e.target.value)} />
          </Field>
          <button className="btn ghost" onClick={exportCsv} disabled={exporting || !classId}>
            {exporting ? "…" : "Ekspor CSV"}
          </button>
        </div>
        {exportError ? <Notice kind="error">{exportError}</Notice> : null}
      </Panel>

      {classId ? (
        <Panel title={`Rekap ${month} — ${summary.data?.effective_days ?? 0} hari efektif`}>
          {summary.loading ? <p className="muted">Memuat…</p> : summary.error ? <Notice kind="error">{summary.error}</Notice> : (
            <table>
              <thead>
                <tr><th>Nama</th><th>NIS</th><th>Hadir</th><th>Izin</th><th>Sakit</th><th>Alpa</th></tr>
              </thead>
              <tbody>
                {summary.data!.items.map((row) => (
                  <tr key={row.student_id}>
                    <td>{row.full_name}</td>
                    <td className="muted">{row.nis}</td>
                    <td>{row.present}</td>
                    <td>{row.permission}</td>
                    <td>{row.sick}</td>
                    <td>{row.absent}</td>
                  </tr>
                ))}
                {summary.data!.items.length === 0 ? <tr><td colSpan={6} className="muted">Belum ada data.</td></tr> : null}
              </tbody>
            </table>
          )}
        </Panel>
      ) : null}
    </>
  );
}

export default function SummaryPage() {
  return (
    <RequireAuth>
      <Shell title="Rekap Presensi" subtitle="Ringkasan bulanan per siswa">
        <SummaryPanel />
      </Shell>
    </RequireAuth>
  );
}
