"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api } from "@/lib/api";

type Notification = {
  id: string;
  kind: string;
  event_date: string;
  title: string;
  body: string;
  read: boolean;
  created_at: string;
};

function NotificationsPanel() {
  const notifications = useData<{ items: Notification[] }>(() => api("/notifications"), "");
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);

  const markRead = async (id: string) => {
    try {
      await api(`/notifications/${id}/read`, { method: "PATCH", body: {} });
      notifications.reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <Panel title={`Notifikasi${notifications.data ? ` (${notifications.data.items.filter((n) => !n.read).length} belum dibaca)` : ""}`}>
      {notifications.loading ? <p className="muted">Memuat…</p> : notifications.error ? <Notice kind="error">{notifications.error}</Notice> : (
        <table>
          <thead><tr><th>Tanggal</th><th>Judul</th><th>Isi</th><th>Status</th><th></th></tr></thead>
          <tbody>
            {notifications.data!.items.map((notification) => (
              <tr key={notification.id} style={{ fontWeight: notification.read ? 400 : 700 }}>
                <td>{notification.event_date}</td>
                <td>{notification.title}</td>
                <td className="muted">{notification.body}</td>
                <td>{notification.read ? "dibaca" : "baru"}</td>
                <td>
                  {notification.read ? null : (
                    <button className="btn small ghost" onClick={() => markRead(notification.id)}>Tandai dibaca</button>
                  )}
                </td>
              </tr>
            ))}
            {notifications.data!.items.length === 0 ? <tr><td colSpan={5} className="muted">Tidak ada notifikasi.</td></tr> : null}
          </tbody>
        </table>
      )}
      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </Panel>
  );
}

export default function NotificationsPage() {
  return (
    <RequireAuth>
      <Shell title="Notifikasi" subtitle="Pemberitahuan untuk Anda">
        <NotificationsPanel />
      </Shell>
    </RequireAuth>
  );
}
