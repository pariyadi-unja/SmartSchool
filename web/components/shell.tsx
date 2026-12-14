"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";

const NAV: { href: string; label: string; roles?: string[] }[] = [
  { href: "/", label: "Ringkasan" },
  { href: "/attendance", label: "Absensi Harian", roles: ["superadmin", "operator", "guru"] },
  { href: "/attendance/summary", label: "Rekap Bulanan" },
  { href: "/submissions", label: "Presensi GPS", roles: ["superadmin", "operator", "guru"] },
  { href: "/lms", label: "LMS", roles: ["superadmin", "operator", "guru"] },
  { href: "/cbt", label: "CBT", roles: ["superadmin", "operator", "guru"] },
  { href: "/grades", label: "Nilai Harian", roles: ["superadmin", "operator", "guru"] },
  { href: "/report-card", label: "E-Rapor" },
  { href: "/notifications", label: "Notifikasi" },
  { href: "/calendar", label: "Kalender", roles: ["superadmin", "operator"] },
  { href: "/academic-years", label: "Tahun Ajaran", roles: ["superadmin", "operator"] },
  { href: "/class-groups", label: "Rombel", roles: ["superadmin", "operator"] },
  { href: "/schedules", label: "Jadwal", roles: ["superadmin", "operator"] },
  { href: "/substitutions", label: "Guru Pengganti", roles: ["superadmin", "operator", "guru"] },
  { href: "/students", label: "Siswa", roles: ["superadmin", "operator"] },
  { href: "/teachers", label: "Guru", roles: ["superadmin", "operator"] },
  { href: "/subjects", label: "Mata Pelajaran", roles: ["superadmin", "operator"] },
  { href: "/finance", label: "Keuangan", roles: ["superadmin", "operator", "bendahara"] },
  { href: "/ppdb", label: "PPDB", roles: ["superadmin", "operator"] },
  { href: "/bk", label: "BK", roles: ["superadmin", "operator", "bk", "guru"] },
  { href: "/school", label: "Profil Sekolah", roles: ["superadmin", "operator"] },
];

export function Shell({ title, subtitle, children }: { title: string; subtitle?: string; children: React.ReactNode }) {
  const { user, signOut } = useAuth();
  const pathname = usePathname();
  const router = useRouter();
  const items = NAV.filter((item) => !item.roles || (user?.roles ?? []).some((role) => item.roles!.includes(role)));

  return (
    <div className="shell">
      <aside className="sidebar">
        <p className="brand">SMART SCHOOL</p>
        <nav>
          {items.map((item) => (
            <Link key={item.href} href={item.href} className={pathname === item.href ? "active" : ""}>
              {item.label}
            </Link>
          ))}
        </nav>
      </aside>
      <div className="main">
        <header className="topbar">
          <div>
            <h1>{title}</h1>
            {subtitle ? <p className="muted">{subtitle}</p> : null}
          </div>
          <div className="who">
            <span>
              {user?.display_name}
              <em className="muted"> · {user?.roles.join(", ")}</em>
            </span>
            <button
              className="btn ghost"
              onClick={() => {
                signOut();
                router.replace("/login");
              }}
            >
              Keluar
            </button>
          </div>
        </header>
        <main className="page">{children}</main>
      </div>
    </div>
  );
}
