"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type User = { id: string; username: string; email: string | null; display_name: string; status: string; roles: string[]; created_at: string };
type Role = { code: string; name: string };

const STATUS_LABEL: Record<string, string> = { active: "aktif", inactive: "nonaktif", locked: "terkunci" };
const STATUS_BADGE: Record<string, string> = { active: "ok", inactive: "bad", locked: "warn" };

function UsersPanel() {
  const users = useData<{ items: User[]; total: number }>(() => api("/users?limit=100"), "");
  const roles = useData<{ items: Role[] }>(() => api("/roles"), "");
  const [form, setForm] = useState({ username: "", email: "", display_name: "", password: "" });
  const [formRoles, setFormRoles] = useState<string[]>(["operator"]);
  const [editRolesFor, setEditRolesFor] = useState<string | null>(null);
  const [editRoles, setEditRoles] = useState<string[]>([]);
  const [resetFor, setResetFor] = useState<string | null>(null);
  const [resetPassword, setResetPassword] = useState("");
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const toggleRole = (code: string, current: string[], setter: (v: string[]) => void) => {
    setter(current.includes(code) ? current.filter((c) => c !== code) : [...current, code]);
  };

  const create = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/users", { method: "POST", body: { ...form, roles: formRoles } });
      setForm({ username: "", email: "", display_name: "", password: "" });
      setStatus({ kind: "ok", text: "Pengguna dibuat." });
      users.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const changeStatus = async (id: string, next: string) => {
    try {
      await api(`/users/${id}/status`, { method: "PATCH", body: { status: next } });
      users.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    }
  };

  const saveRoles = async () => {
    if (!editRolesFor) return;
    setBusy(true);
    setStatus(null);
    try {
      await api(`/users/${editRolesFor}/roles`, { method: "PUT", body: { roles: editRoles } });
      setStatus({ kind: "ok", text: "Peran diperbarui." });
      setEditRolesFor(null);
      users.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const doReset = async () => {
    if (!resetFor || resetPassword.length < 8) {
      setStatus({ kind: "error", text: "Password minimal 8 karakter." });
      return;
    }
    setBusy(true);
    setStatus(null);
    try {
      await api(`/users/${resetFor}/reset-password`, { method: "POST", body: { new_password: resetPassword } });
      setStatus({ kind: "ok", text: "Password direset." });
      setResetFor(null);
      setResetPassword("");
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  return (
    <>
      <Panel title={`Pengguna${users.data ? ` (${users.data.total})` : ""}`}>
        {users.loading ? <p className="muted">Memuat…</p> : users.error ? <Notice kind="error">{users.error}</Notice> : (
          <table>
            <thead><tr><th>Username</th><th>Nama</th><th>Peran</th><th>Status</th><th>Aksi</th></tr></thead>
            <tbody>
              {users.data!.items.map((user) => (
                <tr key={user.id}>
                  <td>{user.username}<br /><span className="muted">{user.email ?? ""}</span></td>
                  <td>{user.display_name}</td>
                  <td>
                    {editRolesFor === user.id ? (
                      <div style={{ display: "flex", flexWrap: "wrap", gap: 4, alignItems: "center" }}>
                        {(roles.data?.items ?? []).map((role) => (
                          <label key={role.code} className="badge info" style={{ cursor: "pointer" }}>
                            <input type="checkbox" checked={editRoles.includes(role.code)}
                              onChange={() => toggleRole(role.code, editRoles, setEditRoles)}
                              style={{ accentColor: "var(--primary)", marginRight: 4, width: 12, height: 12 }} />
                            {role.name}
                          </label>
                        ))}
                        <button className="btn small" onClick={saveRoles} disabled={busy}>Simpan</button>
                        <button className="btn small ghost" onClick={() => setEditRolesFor(null)}>Batal</button>
                      </div>
                    ) : (
                      <>
                        {user.roles.map((role) => <Badge key={role} kind="info" >{role}</Badge>)}
                        <button className="btn small ghost" style={{ marginLeft: 4 }}
                          onClick={() => { setEditRolesFor(user.id); setEditRoles(user.roles); }}>
                          Ubah
                        </button>
                      </>
                    )}
                  </td>
                  <td><Badge kind={STATUS_BADGE[user.status]}>{STATUS_LABEL[user.status]}</Badge></td>
                  <td style={{ whiteSpace: "nowrap" }}>
                    {user.status !== "active" ? (
                      <button className="btn small" onClick={() => changeStatus(user.id, "active")}>Aktifkan</button>
                    ) : (
                      <button className="btn small ghost" onClick={() => changeStatus(user.id, "inactive")}>Nonaktifkan</button>
                    )}
                    <button className="btn small ghost" style={{ marginLeft: 4 }}
                      onClick={() => { setResetFor(user.id); setResetPassword(""); }}>
                      Reset sandi
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
        {resetFor ? (
          <div className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
            <Field label="Password baru (min 8 karakter)">
              <input type="password" value={resetPassword} onChange={(e) => setResetPassword(e.target.value)} />
            </Field>
            <button className="btn" onClick={doReset} disabled={busy}>Terapkan</button>
            <button className="btn ghost" onClick={() => setResetFor(null)}>Batal</button>
          </div>
        ) : null}
      </Panel>

      <Panel title="Buat pengguna baru">
        <form onSubmit={create} className="formGrid">
          <Field label="Username"><input value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} required /></Field>
          <Field label="Email (opsional)"><input type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /></Field>
          <Field label="Nama tampilan"><input value={form.display_name} onChange={(e) => setForm({ ...form, display_name: e.target.value })} required /></Field>
          <Field label="Password (min 8)"><input type="password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} required /></Field>
          <Field label="Peran">
            <div style={{ display: "flex", flexWrap: "wrap", gap: 4 }}>
              {(roles.data?.items ?? []).map((role) => (
                <label key={role.code} className="badge info" style={{ cursor: "pointer" }}>
                  <input type="checkbox" checked={formRoles.includes(role.code)}
                    onChange={() => toggleRole(role.code, formRoles, setFormRoles)}
                    style={{ accentColor: "var(--primary)", marginRight: 4, width: 12, height: 12 }} />
                  {role.name}
                </label>
              ))}
            </div>
          </Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Buat pengguna"}</button>
        </form>
      </Panel>

      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </>
  );
}

export default function UsersPage() {
  return (
    <RequireAuth>
      <Shell title="Pengguna & Peran" subtitle="Kelola akun, status, dan hak akses">
        <UsersPanel />
      </Shell>
    </RequireAuth>
  );
}
