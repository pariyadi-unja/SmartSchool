"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData } from "@/components/ui";
import { api } from "@/lib/api";

type AuditEntry = {
  id: string;
  action: string;
  entity_type: string;
  entity_id: string;
  actor: string;
  request_id: string;
  ip_address: string;
  changes: string;
  occurred_at: string;
};

function AuditPanel() {
  const [action, setAction] = useState("");
  const [entityType, setEntityType] = useState("");

  const query = new URLSearchParams({ limit: "100" });
  if (action) query.set("action", action);
  if (entityType) query.set("entity_type", entityType);
  const audit = useData<{ items: AuditEntry[]; total: number }>(
    () => api(`/audit?${query.toString()}`),
    action + "|" + entityType,
  );

  const prettyChanges = (changes: string) => {
    try {
      return JSON.stringify(JSON.parse(changes), null, 1);
    } catch {
      return changes;
    }
  };

  return (
    <Panel title={`Log aktivitas${audit.data ? ` (${audit.data.total})` : ""}`}>
      <div className="formGrid" style={{ marginBottom: "1rem" }}>
        <Field label="Aksi (mis. login_success)">
          <input value={action} onChange={(e) => setAction(e.target.value)} placeholder="semua aksi" />
        </Field>
        <Field label="Entitas (mis. user)">
          <input value={entityType} onChange={(e) => setEntityType(e.target.value)} placeholder="semua entitas" />
        </Field>
      </div>

      {audit.loading ? <p className="muted">Memuat…</p> : audit.error ? <Notice kind="error">{audit.error}</Notice> : (
        <table>
          <thead><tr><th>Waktu</th><th>Aktor</th><th>Aksi</th><th>Entitas</th><th>IP</th><th>Perubahan</th></tr></thead>
          <tbody>
            {audit.data!.items.map((entry) => (
              <tr key={entry.id}>
                <td style={{ whiteSpace: "nowrap" }}>{entry.occurred_at}</td>
                <td>{entry.actor || <span className="muted">—</span>}</td>
                <td><Badge kind="info">{entry.action}</Badge></td>
                <td className="muted">{entry.entity_type}{entry.entity_id ? ` · ${entry.entity_id.slice(0, 8)}` : ""}</td>
                <td className="muted">{entry.ip_address || "—"}</td>
                <td className="muted" title={prettyChanges(entry.changes)} style={{ maxWidth: 260 }}>
                  {prettyChanges(entry.changes).slice(0, 90)}
                </td>
              </tr>
            ))}
            {audit.data!.items.length === 0 ? <tr><td colSpan={6} className="muted">Tidak ada aktivitas sesuai filter.</td></tr> : null}
          </tbody>
        </table>
      )}
    </Panel>
  );
}

export default function AuditPage() {
  return (
    <RequireAuth>
      <Shell title="Log Audit" subtitle="Jejak perubahan data penting — hanya superadmin">
        <AuditPanel />
      </Shell>
    </RequireAuth>
  );
}
