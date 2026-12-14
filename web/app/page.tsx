"use client";

import Link from "next/link";
import { RequireAuth, useAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Panel, useData } from "@/components/ui";
import { api } from "@/lib/api";

type ListResult = { items: any[]; total: number };

function Dashboard() {
  const { user } = useAuth();
  const students = useData<ListResult>(() => api("/students?limit=1"), "");
  const teachers = useData<ListResult>(() => api("/teachers"), "");
  const groups = useData<{ items: any[] }>(() => api("/class-groups"), "");
  const subjects = useData<{ items: any[] }>(() => api("/subjects"), "");
  const semester = useData<{ semester: any }>(() => api("/semesters/active"), "");
  const year = useData<{ items: any[] }>(() => api("/academic-years"), "");

  const activeYear = year.data?.items.find((y) => y.is_active);

  return (
    <Shell title={`Selamat datang, ${user?.display_name}`} subtitle="Ringkasan operasional sekolah">
      <div className="cards">
        <div className="card"><p className="muted">Siswa aktif</p><p className="big">{students.data?.total ?? "—"}</p></div>
        <div className="card"><p className="muted">Guru</p><p className="big">{teachers.data?.items.length ?? "—"}</p></div>
        <div className="card"><p className="muted">Rombel</p><p className="big">{groups.data?.items.length ?? "—"}</p></div>
        <div className="card"><p className="muted">Mata pelajaran</p><p className="big">{subjects.data?.items.length ?? "—"}</p></div>
      </div>

      <Panel title="Semester berjalan">
        {semester.error ? (
          <p className="muted">Belum ada semester aktif — atur di halaman Tahun Ajaran.</p>
        ) : (
          <p>
            <strong>{activeYear?.name ?? "—"}</strong> · semester {semester.data?.semester.name === "odd" ? "ganjil" : "genap"}{" "}
            ({semester.data?.semester.starts_on} → {semester.data?.semester.ends_on})
          </p>
        )}
      </Panel>

      <Panel title="Aksi cepat">
        <div style={{ display: "flex", flexWrap: "wrap", gap: "0.6rem" }}>
          <Link className="btn ghost" href="/attendance">Input absensi hari ini</Link>
          <Link className="btn ghost" href="/attendance/summary">Lihat rekap bulanan</Link>
          <Link className="btn ghost" href="/submissions">Presensi GPS terbaru</Link>
          <Link className="btn ghost" href="/students">Impor data siswa</Link>
        </div>
      </Panel>
    </Shell>
  );
}

export default function HomePage() {
  return (
    <RequireAuth>
      <Dashboard />
    </RequireAuth>
  );
}
