"use client";

import { createContext, useContext, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { api, clearSession, hasSession, loadSession, login as apiLogin, logout as apiLogout, type User } from "./api";

type AuthState = {
  ready: boolean;
  user: User | null;
  can: (roles: string[]) => boolean;
  signIn: (username: string, password: string) => Promise<void>;
  signOut: () => void;
};

const AuthCtx = createContext<AuthState>({
  ready: false,
  user: null,
  can: () => false,
  signIn: async () => {},
  signOut: () => {},
});

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [ready, setReady] = useState(false);
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    let alive = true;
    (async () => {
      loadSession();
      if (hasSession()) {
        try {
          const d = await api<{ user: User }>("/auth/me");
          if (alive) setUser(d.user);
        } catch {
          clearSession();
        }
      }
      if (alive) setReady(true);
    })();
    return () => {
      alive = false;
    };
  }, []);

  const signIn = async (username: string, password: string) => {
    const signedIn = await apiLogin(username, password);
    setUser(signedIn);
  };

  const signOut = () => {
    apiLogout();
    setUser(null);
  };

  const can = (roles: string[]) =>
    user != null && user.roles.some((role) => roles.includes(role));

  return (
    <AuthCtx.Provider value={{ ready, user, can, signIn, signOut }}>
      {children}
    </AuthCtx.Provider>
  );
}

export const useAuth = () => useContext(AuthCtx);

export function RequireAuth({ children }: { children: React.ReactNode }) {
  const { ready, user } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (ready && !user) router.replace("/login");
  }, [ready, user, router]);

  if (!ready || !user) {
    return (
      <main className="page center">
        <p className="muted">Memuat…</p>
      </main>
    );
  }
  return <>{children}</>;
}
