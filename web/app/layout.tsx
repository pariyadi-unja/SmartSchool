import type { Metadata } from "next";
import { AuthProvider } from "@/lib/auth";
import "./styles.css";

export const metadata: Metadata = {
  title: "Smart School",
  description: "Sistem informasi sekolah terintegrasi",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="id">
      <body>
        <AuthProvider>{children}</AuthProvider>
      </body>
    </html>
  );
}
