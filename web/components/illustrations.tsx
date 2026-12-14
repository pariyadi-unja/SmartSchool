/* Ilustrasi SVG tema-agnostik untuk landing page. Warna memakai token tetap yang
   terbaca di mode terang maupun gelap. */

export function HeroIllustration() {
  return (
    <svg viewBox="0 0 520 420" role="img" aria-label="Ilustrasi presensi Smart School" style={{ width: "100%", height: "auto" }}>
      <defs>
        <linearGradient id="hp1" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#4361ee" />
          <stop offset="1" stopColor="#7b5cf0" />
        </linearGradient>
        <linearGradient id="hp2" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor="#f8fafd" />
          <stop offset="1" stopColor="#e9eefb" />
        </linearGradient>
        <linearGradient id="hp3" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0" stopColor="#12a579" />
          <stop offset="1" stopColor="#2fbf8f" />
        </linearGradient>
      </defs>

      {/* bayangan lembut */}
      <ellipse cx="255" cy="385" rx="185" ry="22" fill="#101625" opacity="0.08" />

      {/* jendela web */}
      <rect x="52" y="40" width="300" height="250" rx="18" fill="url(#hp2)" stroke="#dbe3f0" strokeWidth="2" />
      <rect x="52" y="40" width="300" height="46" rx="18" fill="#ffffff" stroke="#dbe3f0" strokeWidth="2" />
      <rect x="52" y="64" width="300" height="22" fill="#ffffff" />
      <circle cx="74" cy="63" r="5.5" fill="#f26a6f" />
      <circle cx="94" cy="63" r="5.5" fill="#f0ab36" />
      <circle cx="114" cy="63" r="5.5" fill="#2fbf8f" />
      <rect x="76" y="106" width="130" height="14" rx="7" fill="#4361ee" opacity="0.85" />
      <rect x="76" y="132" width="96" height="10" rx="5" fill="#aab6d4" />
      <rect x="76" y="150" width="112" height="10" rx="5" fill="#aab6d4" />
      <rect x="76" y="186" width="252" height="34" rx="10" fill="#ffffff" stroke="#dbe3f0" />
      <circle cx="98" cy="203" r="11" fill="#e8ecfd" />
      <rect x="118" y="195" width="86" height="9" rx="4.5" fill="#33415c" />
      <rect x="118" y="210" width="60" height="7" rx="3.5" fill="#aab6d4" />
      <rect x="76" y="232" width="252" height="34" rx="10" fill="#ffffff" stroke="#dbe3f0" />
      <circle cx="98" cy="249" r="11" fill="#e5f7f0" />
      <rect x="118" y="241" width="96" height="9" rx="4.5" fill="#33415c" />
      <rect x="118" y="256" width="70" height="7" rx="3.5" fill="#aab6d4" />

      {/* ponsel */}
      <rect x="322" y="96" width="156" height="278" rx="26" fill="#1c2437" />
      <rect x="330" y="104" width="140" height="262" rx="19" fill="url(#hp2)" />
      <rect x="368" y="118" width="62" height="10" rx="5" fill="#1c2437" opacity="0.85" />
      <circle cx="356" cy="168" r="16" fill="#e8ecfd" />
      <rect x="352" y="192" width="96" height="10" rx="5" fill="#33415c" />
      <rect x="352" y="210" width="70" height="8" rx="4" fill="#aab6d4" />
      <rect x="346" y="238" width="108" height="52" rx="12" fill="#ffffff" stroke="#dbe3f0" />
      <circle cx="368" cy="264" r="13" fill="url(#hp3)" />
      <path d="M362 264l4.5 4.5 8-8.5" stroke="#fff" strokeWidth="3" fill="none" strokeLinecap="round" strokeLinejoin="round" />
      <rect x="390" y="254" width="50" height="9" rx="4.5" fill="#33415c" />
      <rect x="390" y="269" width="38" height="7" rx="3.5" fill="#aab6d4" />
      <rect x="346" y="300" width="108" height="40" rx="12" fill="#ffffff" stroke="#dbe3f0" />
      <path d="M362 320l3.2 3.2 6.4-7" stroke="#12a579" strokeWidth="2.6" fill="none" strokeLinecap="round" strokeLinejoin="round" />
      <rect x="390" y="313" width="50" height="8" rx="4" fill="#33415c" />

      {/* pin lokasi */}
      <g transform="translate(404 42)">
        <circle cx="26" cy="18" r="26" fill="#fff" stroke="#e3e8f2" strokeWidth="2" />
        <path d="M26 7c-6.4 0-11.5 5-11.5 11.2 0 7.4 11.5 18.6 11.5 18.6s11.5-11.2 11.5-18.6C37.5 12 32.4 7 26 7Z" fill="#4361ee" />
        <circle cx="26" cy="18.4" r="4.6" fill="#fff" />
      </g>

      {/* chip notifikasi */}
      <g transform="translate(52 316)">
        <rect width="196" height="44" rx="22" fill="#1c2437" />
        <circle cx="32" cy="22" r="13" fill="#f0ab36" />
        <path d="M26 22h12M32 16v12" stroke="#fff" strokeWidth="3.2" strokeLinecap="round" />
        <rect x="54" y="14" width="112" height="8" rx="4" fill="#e7ecf7" />
        <rect x="54" y="27" width="82" height="7" rx="3.5" fill="#94a1bb" />
      </g>

      {/* chip foto */}
      <g transform="translate(302 356)">
        <rect width="152" height="44" rx="22" fill="#12a579" />
        <path d="M26 22a9 9 0 1 1 14-4.7M26 22l-3.2-3.2" stroke="#fff" strokeWidth="2.8" fill="none" strokeLinecap="round" />
        <path d="M12 32l9-8 6 5.4 6.4-5.4 9.6 8" stroke="#fff" strokeWidth="2.6" fill="none" strokeLinecap="round" strokeLinejoin="round" />
      </g>
    </svg>
  );
}

export function ModuleIcon({ name }: { name: string }) {
  const paths: Record<string, React.ReactNode> = {
    pin: (
      <>
        <path d="M12 21s-7-5.1-7-11a7 7 0 0 1 14 0c0 5.9-7 11-7 11Z" />
        <circle cx="12" cy="10" r="2.6" />
      </>
    ),
    calendar: (
      <>
        <rect x="3.5" y="5" width="17" height="15.5" rx="2.5" />
        <path d="M3.5 9.5h17M8 2.8V6.4M16 2.8V6.4" />
        <path d="M7.5 13.5h3M13.5 13.5h3M7.5 17h3" />
      </>
    ),
    checklist: (
      <>
        <rect x="3.5" y="4" width="17" height="16" rx="2.5" />
        <path d="m7.5 12.3 2.6 2.6 6.4-6.6" />
        <path d="M7.5 17h9" />
      </>
    ),
    chart: (
      <>
        <path d="M4 4v15.5A.5.5 0 0 0 4.5 20H20" />
        <path d="M8 15.5v-4M12 15.5V8.5M16 15.5v-6.5" />
      </>
    ),
    shield: (
      <>
        <path d="M12 3 5 5.8v5.4c0 4.6 3 7.7 7 9.8 4-2.1 7-5.2 7-9.8V5.8L12 3Z" />
        <path d="m9 11.6 2.2 2.2 3.8-4" />
      </>
    ),
    book: (
      <>
        <path d="M12 6.5C10.4 5.4 8.3 5 6 5c-1 0-1.9.1-2.5.3v13.2c.6-.2 1.5-.3 2.5-.3 2.3 0 4.4.4 6 1.5 1.6-1.1 3.7-1.5 6-1.5 1 0 1.9.1 2.5.3V5.3C19.9 5.1 19 5 18 5c-2.3 0-4.4.4-6 1.5Z" />
        <path d="M12 6.5v13.2" />
      </>
    ),
    inbox: (
      <>
        <path d="M4 13.5 6.2 5h11.6L20 13.5V19a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1v-5.5Z" />
        <path d="M4 13.5h4.6l1.4 2h4l1.4-2H20" />
      </>
    ),
    wallet: (
      <>
        <rect x="3.5" y="6" width="17" height="13" rx="2.5" />
        <path d="M3.5 9.5h17" />
        <circle cx="16.5" cy="14" r="1.6" />
      </>
    ),
    heart: (
      <>
        <path d="M12 19.5 5.6 13a4.4 4.4 0 0 1 6.4-6 4.4 4.4 0 0 1 6.4 6L12 19.5Z" />
      </>
    ),
    bell: (
      <>
        <path d="M12 4a5.5 5.5 0 0 1 5.5 5.5c0 4.2 1.6 5.9 2.2 7H4.3c.6-1.1 2.2-2.8 2.2-7A5.5 5.5 0 0 1 12 4Z" />
        <path d="M10 19.5a2 2 0 0 0 4 0" />
      </>
    ),
  };
  return (
    <svg viewBox="0 0 24 24" width="21" height="21" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden>
      {paths[name] ?? paths.pin}
    </svg>
  );
}

export function MethodIllustration({ name }: { name: "gps" | "rfid" | "face" }) {
  if (name === "gps") {
    return (
      <svg viewBox="0 0 120 96" role="img" aria-label="Presensi GPS dan foto" style={{ width: "100%", height: "auto" }}>
        <rect x="8" y="6" width="70" height="84" rx="12" fill="#1c2437" />
        <rect x="14" y="12" width="58" height="72" rx="8" fill="#eef1f8" />
        <circle cx="43" cy="34" r="11" fill="#e8ecfd" />
        <rect x="24" y="52" width="38" height="7" rx="3.5" fill="#33415c" />
        <rect x="24" y="65" width="26" height="6" rx="3" fill="#aab6d4" />
        <g transform="translate(66 40)">
          <circle cx="22" cy="14" r="22" fill="#fff" stroke="#e3e8f2" />
          <path d="M22 4C15.9 4 11 8.8 11 14.7 11 22.2 22 33 22 33s11-10.8 11-18.3C33 8.8 28.1 4 22 4Z" fill="#4361ee" />
          <circle cx="22" cy="14.6" r="4.4" fill="#fff" />
        </g>
        <g transform="translate(8 62)">
          <rect width="56" height="22" rx="11" fill="#12a579" />
          <path d="M17 11l4.4 4.4 7.4-8" stroke="#fff" strokeWidth="2.6" fill="none" strokeLinecap="round" strokeLinejoin="round" />
        </g>
      </svg>
    );
  }
  if (name === "rfid") {
    return (
      <svg viewBox="0 0 120 96" role="img" aria-label="Presensi kartu RFID" style={{ width: "100%", height: "auto" }}>
        <rect x="10" y="8" width="56" height="80" rx="12" fill="#f0ab36" />
        <rect x="20" y="20" width="36" height="36" rx="8" fill="#fff" opacity="0.9" />
        <path d="M30 30h16M30 37h16M30 44h10" stroke="#1c2437" strokeWidth="2.4" strokeLinecap="round" />
        <circle cx="38" cy="70" r="5" fill="#1c2437" opacity="0.85" />
        <g transform="translate(62 22)">
          <rect width="50" height="60" rx="10" fill="#eef1f8" stroke="#dbe3f0" />
          <circle cx="25" cy="20" r="8" fill="#e8ecfd" />
          <rect x="12" y="36" width="26" height="6" rx="3" fill="#33415c" />
          <rect x="12" y="47" width="18" height="6" rx="3" fill="#aab6d4" />
        </g>
        <path d="M66 52h6m-6 12h6" stroke="#4361ee" strokeWidth="2" strokeLinecap="round" />
        <g transform="translate(84 18)">
          <path d="M13 1.5C7.2 1.5 2.5 6.2 2.5 12S7.2 22.5 13 22.5 23.5 17.8 23.5 12" stroke="#4361ee" strokeWidth="2.4" fill="none" strokeLinecap="round" />
          <path d="M9 6a8.5 8.5 0 0 0 0 12M17 6a8.5 8.5 0 0 1 0 12" stroke="#4361ee" strokeWidth="2" fill="none" strokeLinecap="round" opacity="0.6" />
        </g>
      </svg>
    );
  }
  return (
    <svg viewBox="0 0 120 96" role="img" aria-label="Pengenalan wajah" style={{ width: "100%", height: "auto" }}>
      <rect x="8" y="10" width="104" height="76" rx="14" fill="#eef1f8" stroke="#dbe3f0" />
      <path d="M30 10v-4a4 4 0 0 0-4-4h-8M90 10V6a4 4 0 0 1 4-4h8" stroke="#4361ee" strokeWidth="3" fill="none" strokeLinecap="round" />
      <circle cx="60" cy="52" r="20" fill="#e8ecfd" />
      <circle cx="52" cy="47" r="2.6" fill="#33415c" />
      <circle cx="68" cy="47" r="2.6" fill="#33415c" />
      <path d="M52 58c2.2 2.4 5 3.4 8 3.4s5.8-1 8-3.4" stroke="#33415c" strokeWidth="2.4" fill="none" strokeLinecap="round" />
      <g transform="translate(74 22)">
        <rect width="34" height="22" rx="11" fill="#12a579" />
        <path d="M11 11l4 4 7.4-8" stroke="#fff" strokeWidth="2.4" fill="none" strokeLinecap="round" strokeLinejoin="round" />
      </g>
    </svg>
  );
}
