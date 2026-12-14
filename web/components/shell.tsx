"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useState } from "react";
import { useAuth } from "@/lib/auth";
import { ThemeToggle } from "@/components/theme-toggle";

type NavItem = { href?: string; label: string; roles?: string[]; soon?: boolean };
type NavGroup = { id: string; label: string; icon: string; items: NavItem[] };

const NAV_GROUPS: NavGroup[] = [
  {
    id: "hari-ini", label: "Hari Ini", icon: "home",
    items: [
      { href: "/dashboard", label: "Ringkasan" },
      { href: "/attendance", label: "Absensi Harian", roles: ["superadmin", "operator", "guru"] },
      { href: "/submissions", label: "Presensi GPS", roles: ["superadmin", "operator", "guru"] },
      { href: "/notifications", label: "Notifikasi" },
    ],
  },
  {
    id: "pembelajaran", label: "Pembelajaran", icon: "book",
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
    id: "data-induk", label: "Data Induk", icon: "users",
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
    id: "kesiswaan", label: "Kesiswaan", icon: "heart",
    items: [
      { href: "/bk", label: "BK & Poin", roles: ["superadmin", "operator", "bk", "guru"] },
      { label: "Perizinan & Surat", soon: true, roles: ["superadmin", "operator"] },
      { label: "Ekstrakurikuler", soon: true, roles: ["superadmin", "operator"] },
    ],
  },
  {
    id: "operasional", label: "Operasional", icon: "grid",
    items: [
      { label: "Buku Tamu Digital", soon: true, roles: ["superadmin", "operator"] },
      { label: "Perpustakaan", soon: true, roles: ["superadmin", "operator"] },
      { label: "Kasir Kantin", soon: true, roles: ["superadmin", "operator", "bendahara"] },
      { label: "Surat & Arsip", soon: true, roles: ["superadmin", "operator"] },
    ],
  },
  {
    id: "keuangan", label: "Keuangan", icon: "wallet",
    items: [
      { href: "/finance", label: "Tagihan & Bayar", roles: ["superadmin", "operator", "bendahara"] },
      { label: "Payment Gateway", soon: true, roles: ["superadmin", "operator", "bendahara"] },
    ],
  },
  {
    id: "ppdb", label: "PPDB", icon: "inbox",
    items: [
      { href: "/ppdb", label: "Pendaftar", roles: ["superadmin", "operator"] },
      { label: "Seleksi & Kuota", soon: true, roles: ["superadmin", "operator"] },
    ],
  },
  {
    id: "sistem", label: "Sistem", icon: "cog",
    items: [
      { href: "/school", label: "Profil Sekolah", roles: ["superadmin", "operator"] },
      { href: "/users", label: "Pengguna & Peran", roles: ["superadmin"] },
      { href: "/audit", label: "Log Audit", roles: ["superadmin"] },
      { label: "Perangkat Presensi", soon: true, roles: ["superadmin", "operator"] },
      { label: "Sinkron Dapodik", soon: true, roles: ["superadmin", "operator"] },
    ],
  },
];

function GroupIcon({ name }: { name: string }) {
  const common = {
    viewBox: "0 0 24 24",
    width: 20,
    height: 20,
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 1.8,
    strokeLinecap: "round" as const,
    strokeLinejoin: "round" as const,
  };
  switch (name) {
    case "home":
      return <svg {...common}><path d="M4 10.5 12 4l8 6.5V20a1 1 0 0 1-1 1h-4.5v-6h-5v6H5a1 1 0 0 1-1-1v-9.5Z" /></svg>;
    case "book":
      return <svg {...common}><path d="M12 6.5C10.4 5.4 8.3 5 6 5c-1 0-1.9.1-2.5.3v13.2c.6-.2 1.5-.3 2.5-.3 2.3 0 4.4.4 6 1.5 1.6-1.1 3.7-1.5 6-1.5 1 0 1.9.1 2.5.3V5.3C19.9 5.1 19 5 18 5c-2.3 0-4.4.4-6 1.5Z" /><path d="M12 6.5v13.2" /></svg>;
    case "users":
      return <svg {...common}><circle cx="9" cy="8.5" r="3.2" /><path d="M3.5 19c.6-3 2.8-4.7 5.5-4.7s4.9 1.7 5.5 4.7" /><circle cx="17" cy="9.5" r="2.4" /><path d="M16.5 14.6c2 .5 3.5 2 4 4.4" /></svg>;
    case "heart":
      return <svg {...common}><path d="M12 19.5 5.6 13a4.4 4.4 0 0 1 6.4-6 4.4 4.4 0 0 1 6.4 6L12 19.5Z" /></svg>;
    case "wallet":
      return <svg {...common}><rect x="3.5" y="6" width="17" height="13" rx="2.5" /><path d="M3.5 9.5h17" /><circle cx="16.5" cy="14" r="1.6" /></svg>;
    case "inbox":
      return <svg {...common}><path d="M4 13.5 6.2 5h11.6L20 13.5V19a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1v-5.5Z" /><path d="M4 13.5h4.6l1.4 2h4l1.4-2H20" /></svg>;
    case "grid":
      return <svg {...common}><rect x="4" y="4" width="7" height="7" rx="1.5" /><rect x="13" y="4" width="7" height="7" rx="1.5" /><rect x="4" y="13" width="7" height="7" rx="1.5" /><rect x="13" y="13" width="7" height="7" rx="1.5" /></svg>;
    default:
      return <svg {...common}><circle cx="12" cy="12" r="3.2" /><path d="M12 3.8v2M12 18.2v2M3.8 12h2M18.2 12h2M6.2 6.2l1.4 1.4M16.4 16.4l1.4 1.4M17.8 6.2l-1.4 1.4M7.6 16.4l-1.4 1.4" /></svg>;
  }
}

export function Shell({ title, subtitle, children }: { title: string; subtitle?: string; children: React.ReactNode }) {
  const { user, signOut } = useAuth();
  const pathname = usePathname();
  const router = useRouter();
  const roles = user?.roles ?? [];
  const [open, setOpen] = useState<string | null>(null);

  const visible = NAV_GROUPS.map((group) => ({
    ...group,
    items: group.items.filter((item) => !item.roles || item.roles.some((role) => roles.includes(role))),
  })).filter((group) => group.items.length > 0);

  const activeGroup = (group: NavGroup) =>
    group.items.some((item) => item.href && pathname.startsWith(item.href));

  return (
    <div className="shell">
      <aside className="sidebar" aria-label="Navigasi utama">
        <p className="brand" title="Smart School">SS</p>
        <nav>
          {visible.map((group) => (
            <div
              key={group.id}
              className={`menu-group${open === group.id ? " open" : ""}`}
              onMouseEnter={() => setOpen(group.id)}
              onMouseLeave={() => setOpen(null)}
            >
              <button
                type="button"
                className={`menu-group-btn${activeGroup(group) ? " active-group" : ""}`}
                aria-expanded={open === group.id}
                onClick={() => setOpen(open === group.id ? null : group.id)}
              >
                <GroupIcon name={group.icon} />
                <span>{group.label}</span>
              </button>

              {open === group.id ? (
                <div className="flyout">
                  <p className="flyout-title">{group.label}</p>
                  {group.items.map((item) =>
                    item.soon || !item.href ? (
                      <span key={item.label} className="soon-item" title="Dalam pengembangan">
                        {item.label}
                        <em className="soon-badge">Segera</em>
                      </span>
                    ) : (
                      <Link
                        key={item.label}
                        href={item.href}
                        className={pathname === item.href ? "active" : ""}
                        onClick={() => setOpen(null)}
                      >
                        {item.label}
                      </Link>
                    ),
                  )}
                </div>
              ) : null}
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
