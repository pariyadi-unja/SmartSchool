"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Device = { id: string; name: string; location: string | null; status: string; last_seen_at: string | null; created_at: string };
type Card = { id: string; card_uid: string; holder: string; holder_kind: string; active: boolean };
type Tap = { id: string; card_uid: string; device: string; holder: string; result: string; message: string; tapped_at: string };
type Student = { id: string; nis: string; full_name: string };
type Teacher = { id: string; full_name: string };

const RESULT_BADGE: Record<string, string> = { accepted: "ok", duplicate: "info", unknown_card: "bad", inactive_card: "bad", not_enrolled: "warn", unlinked_teacher: "warn" };

function DevicesPanel() {
  const devices = useData<{ items: Device[] }>(() => api("/attendance-devices"), "");
  const cards = useData<{ items: Card[] }>(() => api("/rfid-cards"), "");
  const students = useData<{ items: Student[] }>(() => api("/students"), "");
  const teachers = useData<{ items: Teacher[] }>(() => api("/teachers"), "");
  const [date, setDate] = useState(todayISO());
  const taps = useData<{ items: Tap[] }>(() => api(`/rfid-taps?date=${date}`), date);

  const [deviceForm, setDeviceForm] = useState({ name: "", location: "" });
  const [cardForm, setCardForm] = useState({ card_uid: "", holder: "" });
  const [simulateUid, setSimulateUid] = useState("");
  const [newKey, setNewKey] = useState<string | null>(null);
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const createDevice = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    setNewKey(null);
    try {
      const result = await api<{ device: Device; device_key: string }>("/attendance-devices", {
        method: "POST",
        body: deviceForm,
      });
      setNewKey(result.device_key);
      setDeviceForm({ name: "", location: "" });
      devices.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const toggleDevice = async (device: Device) => {
    try {
      await api(`/attendance-devices/${device.id}/status`, {
        method: "PATCH",
        body: { status: device.status === "active" ? "inactive" : "active" },
      });
      devices.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  const rotateKey = async (id: string) => {
    try {
      const result = await api<{ device_key: string }>(`/attendance-devices/${id}/rotate-key`, { method: "POST", body: {} });
      setNewKey(result.device_key);
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  const addCard = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    const [kind, id] = cardForm.holder.split(":");
    try {
      await api("/rfid-cards", {
        method: "POST",
        body: {
          card_uid: cardForm.card_uid,
          student_id: kind === "student" ? id : "",
          teacher_id: kind === "teacher" ? id : "",
        },
      });
      setCardForm({ card_uid: "", holder: "" });
      setNotice({ kind: "ok", text: "Kartu terdaftar." });
      cards.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const removeCard = async (id: string) => {
    try {
      await api(`/rfid-cards/${id}`, { method: "DELETE" });
      cards.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  const simulate = async (e: React.FormEvent) => {
    e.preventDefault();
    setNotice(null);
    try {
      const result = await api<{ tap: { result: string; message: string } }>("/rfid-taps/simulate", {
        method: "POST",
        body: { card_uid: simulateUid },
      });
      setNotice({ kind: result.tap.result === "accepted" ? "ok" : "error", text: `Simulasi: ${result.tap.message}` });
      setSimulateUid("");
      taps.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  return (
    <>
      <Panel title="Perangkat RFID">
        {devices.loading ? <p className="muted">Memuat…</p> : devices.error ? <Notice kind="error">{devices.error}</Notice> : (
          <table>
            <thead><tr><th>Nama</th><th>Lokasi</th><th>Status</th><th>Terakhir aktif</th><th>Aksi</th></tr></thead>
            <tbody>
              {devices.data!.items.map((d) => (
                <tr key={d.id}>
                  <td>{d.name}</td>
                  <td className="muted">{d.location ?? "—"}</td>
                  <td>{d.status === "active" ? <Badge kind="ok">aktif</Badge> : <Badge kind="bad">nonaktif</Badge>}</td>
                  <td className="muted">{d.last_seen_at ?? "belum pernah"}</td>
                  <td style={{ whiteSpace: "nowrap" }}>
                    <button className="btn small ghost" onClick={() => toggleDevice(d)}>{d.status === "active" ? "Nonaktifkan" : "Aktifkan"}</button>
                    <button className="btn small ghost" style={{ marginLeft: 4 }} onClick={() => rotateKey(d.id)}>Rotasi key</button>
                  </td>
                </tr>
              ))}
              {devices.data!.items.length === 0 ? <tr><td colSpan={5} className="muted">Belum ada perangkat. Tambahkan ESP32/gateway pembaca kartu.</td></tr> : null}
            </tbody>
          </table>
        )}
        {newKey ? (
          <Notice kind="ok">
            Device key (simpan sekarang — tidak ditampilkan lagi): <code>{newKey}</code>
            <br />
            <span className="muted" style={{ fontSize: "0.78rem" }}>
              Perangkat mengirim: POST /api/v1/iot/rfid/taps dengan header <code>X-Device-Key: {newKey.slice(0, 8)}…</code> dan body <code>{'{"card_uid":"…"}'}</code>.
            </span>
          </Notice>
        ) : null}
        <form onSubmit={createDevice} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
          <Field label="Nama perangkat"><input value={deviceForm.name} onChange={(e) => setDeviceForm({ ...deviceForm, name: e.target.value })} placeholder="mis. Gate Depan" required /></Field>
          <Field label="Lokasi"><input value={deviceForm.location} onChange={(e) => setDeviceForm({ ...deviceForm, location: e.target.value })} placeholder="mis. Lobi utama" /></Field>
          <button className="btn" disabled={busy}>{busy ? "…" : "Tambah perangkat"}</button>
        </form>
      </Panel>

      <Panel title={`Kartu RFID${cards.data ? ` (${cards.data.items.length})` : ""}`}>
        {cards.loading ? <p className="muted">Memuat…</p> : cards.error ? <Notice kind="error">{cards.error}</Notice> : (
          <table>
            <thead><tr><th>UID Kartu</th><th>Pemegang</th><th>Jenis</th><th></th></tr></thead>
            <tbody>
              {cards.data!.items.map((card) => (
                <tr key={card.id}>
                  <td><code>{card.card_uid}</code></td>
                  <td>{card.holder}</td>
                  <td><Badge kind={card.holder_kind === "siswa" ? "info" : "ok"}>{card.holder_kind}</Badge></td>
                  <td><button className="btn small ghost" onClick={() => removeCard(card.id)}>Hapus</button></td>
                </tr>
              ))}
              {cards.data!.items.length === 0 ? <tr><td colSpan={4} className="muted">Belum ada kartu terdaftar.</td></tr> : null}
            </tbody>
          </table>
        )}
        <form onSubmit={addCard} className="formGrid" style={{ marginTop: "1rem", borderTop: "1px solid var(--line)", paddingTop: "1rem" }}>
          <Field label="UID Kartu (hex)"><input value={cardForm.card_uid} onChange={(e) => setCardForm({ ...cardForm, card_uid: e.target.value })} placeholder="mis. A1B2C3D4" required /></Field>
          <Field label="Pemegang">
            <select value={cardForm.holder} onChange={(e) => setCardForm({ ...cardForm, holder: e.target.value })} required>
              <option value="">Pilih siswa / guru…</option>
              {(students.data?.items ?? []).map((s) => (
                <option key={s.id} value={`student:${s.id}`}>Siswa · {s.nis} {s.full_name}</option>
              ))}
              {(teachers.data?.items ?? []).map((t) => (
                <option key={t.id} value={`teacher:${t.id}`}>Guru · {t.full_name}</option>
              ))}
            </select>
          </Field>
          <button className="btn" disabled={busy}>Daftarkan kartu</button>
        </form>
      </Panel>

      <Panel title={`Log tap — ${date}`}>
        <div className="formGrid" style={{ marginBottom: "1rem" }}>
          <Field label="Tanggal"><input type="date" value={date} onChange={(e) => setDate(e.target.value)} /></Field>
          <Field label="Simulasi tap (tanpa perangkat)"><input value={simulateUid} onChange={(e) => setSimulateUid(e.target.value)} placeholder="UID kartu…" /></Field>
          <button className="btn ghost" onClick={simulate} disabled={!simulateUid}>Simulasikan tap</button>
        </div>
        {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
        {taps.loading ? <p className="muted">Memuat…</p> : taps.error ? <Notice kind="error">{taps.error}</Notice> : (
          <table>
            <thead><tr><th>Waktu</th><th>Kartu</th><th>Perangkat</th><th>Pemegang</th><th>Hasil</th></tr></thead>
            <tbody>
              {taps.data!.items.map((tap) => (
                <tr key={tap.id}>
                  <td className="muted">{tap.tapped_at.slice(-8)}</td>
                  <td><code>{tap.card_uid}</code></td>
                  <td>{tap.device}</td>
                  <td>{tap.holder || "—"}</td>
                  <td><Badge kind={RESULT_BADGE[tap.result] ?? "info"}>{tap.result}</Badge><br /><span className="muted" style={{ fontSize: "0.76rem" }}>{tap.message}</span></td>
                </tr>
              ))}
              {taps.data!.items.length === 0 ? <tr><td colSpan={5} className="muted">Belum ada tap tercatat.</td></tr> : null}
            </tbody>
          </table>
        )}
      </Panel>
    </>
  );
}

export default function DevicesPage() {
  return (
    <RequireAuth>
      <Shell title="Perangkat Presensi" subtitle="Reader RFID, kartu, dan log tap">
        <DevicesPanel />
      </Shell>
    </RequireAuth>
  );
}
