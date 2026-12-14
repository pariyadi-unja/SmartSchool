"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Field, Notice, Panel, errMsg, useData } from "@/components/ui";
import { api } from "@/lib/api";

type Profile = {
  name: string;
  npsn: string | null;
  address: string | null;
  latitude: number | null;
  longitude: number | null;
  attendance_radius_m: number;
};

function SchoolForm() {
  const { data, loading, error, reload } = useData<{ profile: Profile }>(() => api("/school/profile"), "");
  const [form, setForm] = useState<Partial<Profile>>({});
  const [status, setStatus] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  if (loading) return <p className="muted">Memuat…</p>;
  if (error) return <Notice kind="error">{error}</Notice>;

  const p = { ...data!.profile, ...form };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setStatus(null);
    try {
      await api("/school/profile", {
        method: "PUT",
        body: {
          name: p.name,
          npsn: p.npsn ?? "",
          address: p.address ?? "",
          latitude: p.latitude ?? undefined,
          longitude: p.longitude ?? undefined,
          attendance_radius_m: p.attendance_radius_m || 100,
        },
      });
      setStatus({ kind: "ok", text: "Profil sekolah tersimpan." });
      setForm({});
      reload();
    } catch (err) {
      setStatus({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Panel title="Titik presensi & identitas sekolah">
      <p className="muted" style={{ marginTop: 0 }}>
        Koordinat dan radius menentukan validitas presensi GPS di aplikasi mobile.
      </p>
      <form onSubmit={submit} className="formGrid">
        <Field label="Nama sekolah">
          <input value={p.name ?? ""} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
        </Field>
        <Field label="NPSN">
          <input value={p.npsn ?? ""} onChange={(e) => setForm({ ...form, npsn: e.target.value })} />
        </Field>
        <Field label="Alamat">
          <input value={p.address ?? ""} onChange={(e) => setForm({ ...form, address: e.target.value })} />
        </Field>
        <Field label="Latitude">
          <input type="number" step="any" value={p.latitude ?? ""} onChange={(e) => setForm({ ...form, latitude: e.target.value === "" ? undefined : Number(e.target.value) })} />
        </Field>
        <Field label="Longitude">
          <input type="number" step="any" value={p.longitude ?? ""} onChange={(e) => setForm({ ...form, longitude: e.target.value === "" ? undefined : Number(e.target.value) })} />
        </Field>
        <Field label="Radius presensi (meter)">
          <input type="number" min={1} value={p.attendance_radius_m} onChange={(e) => setForm({ ...form, attendance_radius_m: Number(e.target.value) })} />
        </Field>
        <button className="btn" disabled={busy}>{busy ? "Menyimpan…" : "Simpan"}</button>
      </form>
      {status ? <Notice kind={status.kind}>{status.text}</Notice> : null}
    </Panel>
  );
}

export default function SchoolPage() {
  return (
    <RequireAuth>
      <Shell title="Profil Sekolah" subtitle="Identitas dan titik geo-fencing presensi">
        <SchoolForm />
      </Shell>
    </RequireAuth>
  );
}
