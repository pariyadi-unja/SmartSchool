"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/lib/auth";
import { Notice } from "@/components/ui";
import { errMsg } from "@/components/ui";
import { ThemeToggle } from "@/components/theme-toggle";

export default function LoginPage() {
  const { signIn, user, ready } = useAuth();
  const router = useRouter();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (ready && user) router.replace("/dashboard");
  }, [ready, user, router]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await signIn(username.trim(), password);
      router.replace("/dashboard");
    } catch (err) {
      setError(errMsg(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <main className="page center">
      <div style={{ position: "fixed", top: "1rem", right: "1rem" }}>
        <ThemeToggle />
      </div>
      <form onSubmit={submit} className="panel" style={{ maxWidth: 360, width: "100%" }}>
        <p className="brand" style={{ color: "var(--primary)", fontSize: "0.72rem", fontWeight: 800, letterSpacing: "0.2em", marginTop: 0 }}>
          SMART SCHOOL
        </p>
        <h1 style={{ marginBottom: "1.2rem" }}>Masuk</h1>
        <div style={{ display: "grid", gap: "0.9rem" }}>
          <label className="field">
            <span>Username / Email</span>
            <input value={username} onChange={(e) => setUsername(e.target.value)} autoFocus required />
          </label>
          <label className="field">
            <span>Password</span>
            <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          </label>
          {error ? <Notice kind="error">{error}</Notice> : null}
          <button className="btn" disabled={busy}>
            {busy ? "Memproses…" : "Masuk"}
          </button>
        </div>
      </form>
    </main>
  );
}
