"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Submission = {
  id: string;
  user_id: string;
  method: string;
  result: "accepted" | "needs_review" | "rejected";
  photo_status: string;
  mock_location: boolean;
  distance_m: number | null;
  reject_reason: string | null;
  local_date: string;
  server_received_at: string;
};

const RESULT_BADGE: Record<string, string> = {
  accepted: "ok",
  needs_review: "warn",
  rejected: "bad",
};

const RESULT_LABEL: Record<string, string> = {
  accepted: "diterima",
  needs_review: "perlu review",
  rejected: "ditolak",
};

function SubmissionsPanel() {
  const [date, setDate] = useState(todayISO());
  const [result, setResult] = useState("");

  const query = new URLSearchParams({ date, limit: "100" });
  if (result) query.set("result", result);
  const submissions = useData<{ items: Submission[]; total: number }>(
    () => api(`/attendance/submissions?${query.toString()}`),
    date + "|" + result,
  );

  return (
    <Panel title={`Presensi GPS${submissions.data ? ` (${submissions.data.total})` : ""}`}>
      <div className="formGrid" style={{ marginBottom: "1rem" }}>
        <Field label="Tanggal">
          <input type="date" value={date} onChange={(e) => setDate(e.target.value)} />
        </Field>
        <Field label="Hasil">
          <select value={result} onChange={(e) => setResult(e.target.value)}>
            <option value="">Semua</option>
            <option value="accepted">Diterima</option>
            <option value="needs_review">Perlu review</option>
            <option value="rejected">Ditolak</option>
          </select>
        </Field>
      </div>

      {submissions.loading ? <p className="muted">Memuat…</p> : submissions.error ? (
        <Notice kind="error">{submissions.error}</Notice>
      ) : (
        <table>
              <thead>
                <tr><th>Waktu</th><th>Metode</th><th>Hasil</th><th>Jarak</th><th>Foto</th><th>Catatan</th></tr>
              </thead>
              <tbody>
                {submissions.data!.items.map((submission) => (
                  <tr key={submission.id}>
                    <td>{new Date(submission.server_received_at).toLocaleString("id-ID")}</td>
                    <td>{submission.method}</td>
                    <td>
                      <Badge kind={RESULT_BADGE[submission.result]}>{RESULT_LABEL[submission.result]}</Badge>
                      {submission.mock_location ? <span> <Badge kind="warn">mock</Badge></span> : null}
                    </td>
                    <td>{submission.distance_m != null ? `${Math.round(submission.distance_m)} m` : "—"}</td>
                    <td>
                      {submission.photo_status === "uploaded" ? (
                        <button
                          className="btn small ghost"
                          onClick={async () => {
                            try {
                              const { url } = await api<{ url: string }>(`/attendance/submissions/${submission.id}/photo-url`);
                              window.open(url, "_blank", "noopener");
                            } catch {
                              /* presign expired or missing */
                            }
                          }}
                        >
                          Lihat foto
                        </button>
                      ) : submission.photo_status}
                    </td>
                    <td className="muted">{submission.reject_reason ?? "—"}</td>
                  </tr>
                ))}
                {submissions.data!.items.length === 0 ? <tr><td colSpan={6} className="muted">Tidak ada presensi pada tanggal ini.</td></tr> : null}
              </tbody>
        </table>
      )}
    </Panel>
  );
}

export default function SubmissionsPage() {
  return (
    <RequireAuth>
      <Shell title="Presensi GPS" subtitle="Bukti presensi mobile dengan lokasi dan foto">
        <SubmissionsPanel />
      </Shell>
    </RequireAuth>
  );
}
