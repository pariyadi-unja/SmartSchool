"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type ReportRow = {
  subject_name: string;
  teacher_name: string;
  avg_tugas: number | null;
  avg_uh: number | null;
  final: number | null;
  entry_count: number;
};

type Report = {
  student: { nis: string; full_name: string; gender: string | null; birth_date: string | null };
  semester: { name: string; starts_on: string; ends_on: string };
  rows: ReportRow[];
  attendance: { present: number; permission: number; sick: number; absent: number };
};

function ReportCardPanel() {
  const students = useData<{ items: Student[] }>(() => api("/students"), "");
  const semester = useData<{ semester: { id: string; name: string } }>(() => api("/semesters/active"), "");
  const [studentId, setStudentId] = useState("");
  const semesterId = semester.data?.semester.id ?? "";

  const report = useData<{ report: Report }>(
    () =>
      studentId && semesterId
        ? api(`/report-card?student_id=${studentId}&semester_id=${semesterId}`)
        : Promise.reject(new Error("skip")),
    studentId + "|" + semesterId,
  );
  const hasReport = report.data?.report != null;

  return (
    <>
      <Panel title="E-Rapor Semester Aktif">
        <div className="formGrid">
          <Field label="Siswa">
            <select value={studentId} onChange={(e) => setStudentId(e.target.value)}>
              <option value="">Pilih siswa…</option>
              {(students.data?.items ?? []).map((student) => (
                <option key={student.id} value={student.id}>{student.nis} · {student.full_name}</option>
              ))}
            </select>
          </Field>
          <button className="btn ghost" onClick={() => window.print()} disabled={!studentId}>Cetak</button>
        </div>
        {report.data && !report.data.report ? <Notice kind="error">{errMsg(new Error("load"))}</Notice> : null}
      </Panel>

      {studentId && hasReport ? (
        <Panel title={`Rapor — ${report.data!.report!.student.full_name} (${report.data!.report!.student.nis})`}>
          <p className="muted" style={{ marginTop: 0 }}>
            Semester {report.data!.report!.semester.name === "odd" ? "ganjil" : "genap"} ·{" "}
            {report.data!.report!.semester.starts_on} → {report.data!.report!.semester.ends_on}
          </p>
          <table>
            <thead>
              <tr><th>Mapel</th><th>Guru</th><th>Rata Tugas</th><th>Rata UH</th><th>Nilai Akhir</th></tr>
            </thead>
            <tbody>
              {report.data!.report!.rows.map((row) => (
                <tr key={row.subject_name}>
                  <td>{row.subject_name}</td>
                  <td>{row.teacher_name}</td>
                  <td>{row.avg_tugas != null ? row.avg_tugas.toFixed(1) : "—"}</td>
                  <td>{row.avg_uh != null ? row.avg_uh.toFixed(1) : "—"}</td>
                  <td><strong>{row.final != null ? row.final.toFixed(1) : "—"}</strong></td>
                </tr>
              ))}
            </tbody>
          </table>
          <p style={{ marginTop: "1rem" }}>
            <strong>Kehadiran:</strong>{" "}
            Hadir {report.data!.report!.attendance.present} · Izin {report.data!.report!.attendance.permission} ·{" "}
            Sakit {report.data!.report!.attendance.sick} · Alpa {report.data!.report!.attendance.absent}
          </p>
        </Panel>
      ) : studentId ? (
        <Panel title="Rapor">
          {report.error ? <Notice kind="error">{report.error}</Notice> : <p className="muted">Memuat…</p>}
        </Panel>
      ) : null}
    </>
  );
}

type Student = { id: string; nis: string; full_name: string };

export default function ReportCardPage() {
  return (
    <RequireAuth>
      <Shell title="E-Rapor" subtitle="Rapor semester dengan nilai akhir & kehadiran">
        <ReportCardPanel />
      </Shell>
    </RequireAuth>
  );
}
