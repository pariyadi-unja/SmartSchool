"use client";

import { useCallback, useEffect, useState } from "react";
import { ApiError } from "@/lib/api";

type DataState<T> = {
  data: T | null;
  error: string | null;
  loading: boolean;
  reload: () => void;
};

// useData loads data for a given key and re-runs whenever the key changes.
// `reload` re-runs the fetcher without changing the key.
export function useData<T>(fn: () => Promise<T>, key: string): DataState<T> {
  const [state, setState] = useState<{ data: T | null; error: string | null; loading: boolean }>({
    data: null,
    error: null,
    loading: true,
  });
  const [tick, setTick] = useState(0);
  const reload = useCallback(() => setTick((t) => t + 1), []);

  useEffect(() => {
    let alive = true;
    fn()
      .then((data) => {
        if (alive) setState({ data, error: null, loading: false });
      })
      .catch((e: unknown) => {
        if (alive) {
          setState({
            data: null,
            error: e instanceof ApiError ? e.message : "Gagal memuat data",
            loading: false,
          });
        }
      });
    return () => {
      alive = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, tick]);

  return { ...state, reload };
}

export function errMsg(e: unknown): string {
  if (e instanceof ApiError) return e.message;
  if (e instanceof Error) return e.message;
  return "Terjadi kesalahan";
}

export function Panel({ title, children, actions }: { title: string; children: React.ReactNode; actions?: React.ReactNode }) {
  return (
    <section className="panel">
      <header className="panelHead">
        <h2>{title}</h2>
        {actions}
      </header>
      {children}
    </section>
  );
}

export function Notice({ kind, children }: { kind: "error" | "ok"; children: React.ReactNode }) {
  return <p className={`notice ${kind}`}>{children}</p>;
}

export function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="field">
      <span>{label}</span>
      {children}
    </label>
  );
}

export function Badge({ kind, children }: { kind: string; children: React.ReactNode }) {
  return <span className={`badge ${kind}`}>{children}</span>;
}
