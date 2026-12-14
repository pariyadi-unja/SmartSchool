"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Notice, Panel, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type ImportSummary = {
  created: number;
  updated: number;
  enrolled: number;
  skipped: number;
  errors: { line?: number; reason: string }[];
};

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";

function DapodikPanel() {
  const [studentResult, setStudentResult] = useState<ImportSummary | null>(null);
  const [teacherResult, setTeacherResult] = useState<ImportSummary | null>(null);
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const importCsv = async (kind: "students" | "teachers", file: File) => {
    setBusy(true);
    setStatus(null);
    try {
      const text = await file.text();
      const result = await api<ImportSummary>(`/dapodik/import/${kind}`, {
        method: "POST",
        body: text,
        contentType: "text/csv",
      });
      if (kind === "students") setStudentResult(result); else setTeacherResult(result);
      setStatus({ kind: "ok", text: `Impor ${kind === "students" ? "siswa" : "guru"} selesai.` });
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const download = async (kind: "students" | "teachers") => {
    setStatus(null);
    try {
      const token = localStorage.getItem("ss_access");
      const res = await fetch(`${API_URL}/dapodik/export/${kind}`, {
        headers: { Authorization: `Bearer ${token}` },
      });
      if (!res.ok) throw new Error("Unduh gagal");
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = kind === "students" ? "dapodik-siswa.csv" : "dapodik-guru.csv";
      link.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <>
      <Panel title="Impor dari Dapodik">
        <p className="muted" style={{ marginTop: 0 }}>
          Unggah hasil unduhan Dapodik (CSV). Kolom yang dikenali (fleksibel, pemisah koma atau titik koma):
          <strong> nisn, nis, nama, jenis_kelamin, tanggal_lahir, rombel</strong> untuk siswa;{" "}
          <strong>nuptk, nip, nama</strong> untuk guru. Baris yang sudah ada dicocokkan lewat NISN/NIS lalu diperbarui,
          dan rombel pada semester aktif terisi otomatis.
        </p>
        <div className="formGrid">
          <label className="btn ghost" style={{ display: "inline-block", textAlign: "center" }}>
            {busy ? "Memproses…" : "Unggah CSV Siswa"}
            <input type="file" accept=".csv,text/csv" style={{ display: "none" }}
              onChange={(e) => { const file = e.target.files?.[0]; if (file) importCsv("students", file); e.target.value = ""; }} />
          </label>
          <label className="btn ghost" style={{ display: "inline-block", textAlign: "center" }}>
            {busy ? "Memproses…" : "Unggah CSV Guru"}
            <input type="file" accept=".csv,text/csv" style={{ display: "none" }}
              onChange={(e) => { const file = e.target.files?.[0]; if (file) importCsv("teachers", file); e.target.value = ""; }} />
          </label>
        </div>
        {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
      </Panel>

      {studentResult ? (
        <Panel title="Hasil impor siswa">
          <p style={{ margin: 0 }}>
            <strong>{studentResult.created}</strong> baru · <strong>{studentResult.updated}</strong> diperbarui ·{" "}
            <strong>{studentResult.enrolled}</strong> masuk rombel · <strong>{studentResult.errors.length}</strong> galat
          </p>
          {studentResult.errors.length > 0 ? (
            <ul className="muted" style={{ margin: "0.5rem 0 0", paddingLeft: "1.2rem", fontSize: "0.82rem" }}>
              {studentResult.errors.slice(0, 10).map((e, i) => <li key={i}>{e.line ? `baris ${e.line}: ` : ""}{e.reason}</li>)}
            </ul>
          ) : null}
        </Panel>
      ) : null}

      {teacherResult ? (
        <Panel title="Hasil impor guru">
          <p style={{ margin: 0 }}>
            <strong>{teacherResult.created}</strong> baru · <strong>{teacherResult.updated}</strong> diperbarui ·{" "}
            <strong>{teacherResult.errors.length}</strong> galat
          </p>
          {teacherResult.errors.length > 0 ? (
            <ul className="muted" style={{ margin: "0.5rem 0 0", paddingLeft: "1.2rem", fontSize: "0.82rem" }}>
              {teacherResult.errors.slice(0, 10).map((e, i) => <li key={i}>{e.line ? `baris ${e.line}: ` : ""}{e.reason}</li>)}
            </ul>
          ) : null}
        </Panel>
      ) : null}

      <Panel title="Ekspor ke format Dapodik">
        <p className="muted" style={{ marginTop: 0 }}>
          Unduh data siswa/guru dalam format CSV (pemisah titik koma, tanggal DD-MM-YYYY) siap menjadi bahan
          pembanding atau unggahan ke aplikasi Dapodik.
        </p>
        <div className="formGrid">
          <button className="btn" onClick={() => download("students")}>Unduh CSV Siswa</button>
          <button className="btn" onClick={() => download("teachers")}>Unduh CSV Guru</button>
        </div>
      </Panel>
    </>
  );
}

export default function DapodikPage() {
  return (
    <RequireAuth>
      <Shell title="Sinkron Dapodik" subtitle="Jembatan data siswa & guru dengan aplikasi Dapodik">
        <DapodikPanel />
      </Shell>
    </RequireAuth>
  );
}
