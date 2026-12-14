"use client";

const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1";

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

let accessToken: string | null = null;
let refreshToken: string | null = null;

export function loadSession() {
  if (typeof window === "undefined") return;
  accessToken = localStorage.getItem("ss_access");
  refreshToken = localStorage.getItem("ss_refresh");
}

export function hasSession(): boolean {
  return accessToken != null;
}

export function saveSession(access: string, refresh: string) {
  accessToken = access;
  refreshToken = refresh;
  localStorage.setItem("ss_access", access);
  localStorage.setItem("ss_refresh", refresh);
}

export function clearSession() {
  accessToken = null;
  refreshToken = null;
  localStorage.removeItem("ss_access");
  localStorage.removeItem("ss_refresh");
}

async function refreshTokens(): Promise<boolean> {
  if (!refreshToken) return false;
  let res: Response;
  try {
    res = await fetch(`${API_URL}/auth/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
  } catch {
    return false;
  }
  if (!res.ok) return false;
  const data = await res.json();
  saveSession(data.session.access_token, data.session.refresh_token);
  return true;
}

export async function api<T = any>(
  path: string,
  opts: { method?: string; body?: unknown; contentType?: string } = {},
): Promise<T> {
  const method = opts.method ?? "GET";
  const headers: Record<string, string> = {};
  if (accessToken) headers.Authorization = `Bearer ${accessToken}`;

  let body: string | undefined;
  if (opts.body !== undefined) {
    headers["Content-Type"] = opts.contentType ?? "application/json";
    body = typeof opts.body === "string" ? opts.body : JSON.stringify(opts.body);
  }

  let res = await fetch(`${API_URL}${path}`, { method, headers, body });
  if (res.status === 401 && (await refreshTokens())) {
    headers.Authorization = `Bearer ${accessToken}`;
    res = await fetch(`${API_URL}${path}`, { method, headers, body });
  }

  if (!res.ok) {
    let message = res.statusText || "Permintaan gagal";
    try {
      const payload = await res.json();
      if (payload?.message) message = payload.message;
    } catch {
      // keep default message
    }
    throw new ApiError(res.status, message);
  }
  return res.json() as Promise<T>;
}

export async function login(username: string, password: string): Promise<User> {
  const res = await fetch(`${API_URL}/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ username, password }),
  });
  if (!res.ok) {
    const message = res.status === 429 ? "Terlalu banyak percobaan, tunggu beberapa menit" : "Username atau password salah";
    throw new ApiError(res.status, message);
  }
  const data = await res.json();
  saveSession(data.session.access_token, data.session.refresh_token);
  return data.user as User;
}

export async function logout() {
  try {
    await api("/auth/logout", { method: "POST", body: {} });
  } catch {
    // session may already be invalid; clear locally regardless
  }
  clearSession();
}

export type User = {
  id: string;
  username: string;
  display_name: string;
  status: string;
  roles: string[];
};

export function todayISO(): string {
  return new Date().toLocaleDateString("en-CA");
}
