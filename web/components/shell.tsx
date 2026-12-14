"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";
import { ThemeToggle } from "@/components/theme-toggle";

type NavItem = { href?: string; label: string; roles?: string[]; soon?: boolean };
type NavGroup = { label: string; items: NavItem[] };

const NAV_GROUPS: NavGroup[] = [
  {
    label: "Hari Ini",
    items: [
      { href: "/dashboard", label: "Ringkasan" },
      { href: "/attendance", label: "Absensi Harian", roles: ["superadmin", "operator", "guru"] },
      { href: "/submissions", label: "Presensi GPS", roles: ["superadmin", "operator", "guru"] },
      { href: "/notifications", label: "Notifikasi" },
    ],
  },
  {
    label: "Pembelajaran",
    items: [
      { href: "/schedules", label: "Jadwal", roles: ["superadmin", "operator"] },
      { href: "/substitutions", label: "Guru Pengganti", roles: ["superadmin", "operator", "guru"] },
      { href: "/lms", label: "LMS", roles: ["superadmin", "operator", "guru"] },
      { href: "/cbt", label: "CBT", roles: ["superadmin", "operator", "guru"] },
      { href: "/grades", label: "Nilai Harian", roles: ["superadmin", "operator", "guru"] },
      { href: "/report-card", label: "E-Rapor" },
      { label: "RPP & Jurnal Guru", soon: true, roles: ["superadmin", "operator", "guru"] },
    ],
  },
  {
    label: "Data Induk",
    items: [
      { href: "/students", label: "Siswa", roles: ["superadmin", "operator"] },
      { href: "/teachers", label: "Guru", roles: ["superadmin", "operator"] },
      { href: "/subjects", label: "Mata Pelajaran", roles: ["superadmin", "operator"] },
      { href: "/class-groups", label: "Rombel", roles: ["superadmin", "operator"] },
      { href: "/academic-years", label: "Tahun Ajaran", roles: ["superadmin", "operator"] },
      { href: "/calendar", label: "Kalender", roles: ["superadmin", "operator"] },
      { label: "Pegawai & Gaji", soon: true, roles: ["superadmin", "operator"] },
    ],
  },
  {
    label: "Kesiswaan",
    items: [
      { href: "/bk", label: "BK & Poin", roles: ["superadmin", "operator", "bk", "guru"] },
      { label: "Perizinan & Surat", soon: true, roles: ["superadmin", "operator"] },
      { label: "Ekstrakurikuler", soon: true, roles: ["superadmin", "operator"] },
    ],
  },
  {
    label: "Keuangan",
    items: [
      { href: "/finance", label: "Tagihan & Bayar", roles: ["superadmin", "operator", "bendahara"] },
      { label: "Payment Gateway", soon: true, roles: ["superadmin", "operator", "bendahara"] },
    ],
  },
  {
    label: "PPDB",
    items: [
      { href: "/ppdb", label: "Pendaftar", roles: ["superadmin", "operator"] },
      { label: "Seleksi & Kuota", soon: true, roles: ["superadmin", "operator"] },
    ],
  },
  {
    label: "Sistem",
    items: [
      { href: "/school", label: "Profil Sekolah", roles: ["superadmin", "operator"] },
      { label: "Pengguna & Peran", soon: true, roles: ["superadmin"] },
      { label: "Log Audit", soon: true, roles: ["superadmin"] },
      { label: "Perangkat Presensi", soon: true, roles: ["superadmin", "operator"] },
      { label: "Sinkron Dapodik", soon: true, roles: ["superadmin", "operator"] },
    ],
  },
];

export function Shell({ title, subtitle, children }: { title: string; subtitle?: string; children: React.ReactNode }) {
  const { user, signOut } = useAuth();
  const pathname = usePathname();
  const router = useRouter();
  const roles = user?.roles ?? [];

  const visible = NAV_GROUPS.map((group) => ({
    ...group,
    items: group.items.filter((item) => !item.roles || item.roles.some((role) => roles.includes(role))),
  })).filter((group) => group.items.length > 0);

  return (
    <div className="shell">
      <aside className="sidebar">
        <p className="brand">SMART SCHOOL</p>
        <nav>
          {visible.map((group) => (
            <div key={group.label} style={{ marginBottom: "0.8rem" }}>
              <p style={{ color: "var(--muted)", font: "700 0.62rem/1 system-ui, sans-serif", letterSpacing: "0.14em", margin: "0 0 0.3rem 0.7rem", textTransform: "uppercase" }}>
                {group.label}
              </p>
              {group.items.map((item) =>
                item.soon || !item.href ? (
                  <span
                    key={item.label}
                    className="soon-item"
                    title="Dalam pengembangan"
                  >
                    {item.label}
                    <em className="soon-badge">Segera</em>
                  </span>
                ) : (
                  <Link key={item.label} href={item.href} className={pathname === item.href ? "active" : ""}>
                    {item.label}
                  </Link>
                ),
              )}
            </div>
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
            <ThemeToggle compact />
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
