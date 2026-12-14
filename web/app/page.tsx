import "./landing.css";
import Link from "next/link";
import { HeroIllustration, MethodIllustration, ModuleIcon } from "@/components/illustrations";
import { ThemeToggle } from "@/components/theme-toggle";

const FEATURES = [
  { icon: "pin", title: "Presensi GPS + Foto", body: "Kehadiran guru dan siswa dicatat dengan koordinat yang divalidasi server serta bukti foto. Saat jaringan sekolah lesu, presensi tetap masuk antrean dan terkirim sendiri." },
  { icon: "calendar", title: "Akademik & Jadwal", body: "Tahun ajaran, rombel, dan jadwal mengajar dengan penahan bentrok otomatis. Mengganti guru berhalangan hanya butuh dua klik." },
  { icon: "checklist", title: "Absensi Kelas & Rekap", body: "Satu rombel selesai diabsen kurang dari satu menit. Rekap bulanan per siswa dan per kelas siap diekspor kapan saja." },
  { icon: "chart", title: "Nilai & E-Rapor", body: "Tugas dan ulangan harian mengalir menjadi rapor semester, lengkap dengan ringkasan kehadiran, siap dicetak." },
  { icon: "shield", title: "Ujian CBT", body: "Timer dihitung di server, kunci jawaban tidak pernah dikirim ke perangkat siswa, dan soal pilihan ganda dinilai otomatis." },
  { icon: "book", title: "LMS", body: "Materi dan tugas dengan lampiran dokumen; siswa mengumpulkan pekerjaan langsung dari ponselnya." },
  { icon: "inbox", title: "PPDB Online", body: "Pendaftaran tanpa akun, status bisa dicek dengan nomor registrasi, dan akun siswa terbentuk otomatis saat daftar ulang." },
  { icon: "wallet", title: "Keuangan", body: "Tagihan SPP diterbitkan per rombel, pembayaran boleh dicicil, dan status lunas berubah sendiri." },
  { icon: "heart", title: "Kesiswaan & BK", body: "Catatan konseling terjaga kerahasiaannya untuk guru BK, sementara poin pelanggaran dan penghargaan terekam rapi." },
  { icon: "bell", title: "Portal Wali", body: "Orang tua menerima pemberitahuan ketika anak tercatat tidak hadir, tanpa perlu menunggu laporan bulanan." },
];

const METHODS = [
  { art: "gps" as const, status: "live", label: "Tersedia", title: "GPS + Foto Selfie", body: "Tanpa perangkat apa pun: ponsel guru dan siswa menjadi alat presensi, divalidasi radius di sisi server." },
  { art: "rfid" as const, status: "soon", label: "Segera", title: "Kartu RFID", body: "Mesin tap di gerbang sekolah mengirim data lewat MQTT; desainnya sudah disiapkan sejak awal." },
  { art: "face" as const, status: "plan", label: "Rencana", title: "Pengenalan Wajah", body: "Opt-in dengan persetujuan orang tua sesuai ketentuan data biometrik UU PDP, selalu dengan alternatif presensi lain." },
];

const ROLES = [
  { initial: "SA", name: "Superadmin", desc: "Kendali penuh sistem dan konfigurasi." },
  { initial: "TU", name: "Operator TU", desc: "Master data, akun, rekap, PPDB." },
  { initial: "KS", name: "Kepala Sekolah", desc: "Pantauan menyeluruh, semua laporan." },
  { initial: "GR", name: "Guru", desc: "Absensi kelas, nilai, LMS, CBT." },
  { initial: "SW", name: "Siswa", desc: "Presensi, tugas, ujian, e-rapor." },
  { initial: "WL", name: "Wali / Ortu", desc: "Kabar presensi dan tagihan anak." },
  { initial: "BK", name: "Guru BK", desc: "Konseling rahasia dan poin tata tertib." },
  { initial: "BD", name: "Bendahara", desc: "Tagihan SPP dan pembayaran." },
];

const STEPS = [
  { n: "01", title: "Ceritakan kebutuhan", body: "Kami petakan modul yang benar-benar dipakai sekolah Anda." },
  { n: "02", title: "Pilot terbatas", body: "Dua kelas mencoba lebih dulu, data lama kami bantu impor." },
  { n: "03", title: "Pelatihan", body: "Operator dan guru dilatih sampai input harian terasa ringan." },
  { n: "04", title: "Sekolah penuh", body: "Seluruh rombel beroperasi, pendampingan tetap terbuka." },
];

const FAQS = [
  { q: "Apakah sekolah harus menyediakan server sendiri?", a: "Tidak. Sistem berjalan di server yang sudah dikelola dengan pencadangan harian otomatis. Sekolah cukup membuka peramban — tanpa instalasi khusus." },
  { q: "Bagaimana kalau internet sekolah sering terputus?", a: "Presensi mobile dirancang offline-first: catatan masuk antrean di perangkat dan terkirim otomatis begitu koneksi kembali, tanpa data hilang. Presensi manual lewat web tetap tersedia sebagai cadangan." },
  { q: "Bagaimana perlindungan data foto dan lokasi presensi?", a: "Kami mengikuti UU PDP: foto hanya untuk verifikasi, koordinat dicatat saat presensi saja (bukan pelacakan), akses dibatasi per peran, dan foto dibersihkan otomatis sesuai masa retensi." },
  { q: "Apakah harus membeli perangkat presensi?", a: "Tidak untuk memulai. GPS + foto memakai ponsel yang sudah ada. Mesin kartu RFID bersifat opsional dan dapat ditambahkan kemudian tanpa mengubah sistem." },
  { q: "Berapa biayanya?", a: "Sesuai modul yang dipilih dan skala sekolah. Untuk pilot dan sekolah mitra awal, skema biaya dibahas langsung saat konsultasi." },
];

export default function LandingPage() {
  return (
    <div className="lp">
      <header className="lp-top">
        <p className="lp-brand"><span className="dot" aria-hidden /> SMART SCHOOL</p>
        <nav className="lp-nav">
          <a href="#fitur">Fitur</a>
          <a href="#presensi">Metode Presensi</a>
          <a href="#peran">Peran</a>
          <a href="#mulai">Cara Mulai</a>
          <a href="#faq">Tanya Jawab</a>
        </nav>
        <div className="lp-actions">
          <ThemeToggle compact />
          <Link className="lp-btn ghost" href="/login">Masuk</Link>
          <a className="lp-btn grad" href="#mulai">Minta Demo</a>
        </div>
      </header>

      <section className="lp-hero">
        <div>
          <p className="lp-kicker">Administrasi · Akademik · Presensi · Keuangan</p>
          <h1>Sekolah tertata, <em>kehadiran tercatat</em>, orang tua tenang.</h1>
          <p className="lp-lead">
            Smart School menyatukan administrasi, akademik, pembelajaran, presensi, dan keuangan
            dalam satu aplikasi — dirancang untuk koneksi sekolah yang tidak selalu sempurna,
            dan dibangun tunduk pada UU Pelindungan Data Pribadi sejak hari pertama.
          </p>
          <div className="lp-hero-cta">
            <Link className="lp-btn grad" href="/login">Masuk ke Backoffice</Link>
            <a className="lp-btn ghost" href="#fitur">Jelajahi Fitur</a>
          </div>
          <div className="lp-trust">
            <span>Offline-first</span>
            <span>Validasi di server</span>
            <span>Siap UU PDP</span>
            <span>Modular</span>
          </div>
        </div>
        <div className="lp-hero-art">
          <HeroIllustration />
        </div>
      </section>

      <section className="lp-stats">
        <div><strong>10</strong><span>Modul inti aktif</span></div>
        <div><strong>8</strong><span>Peran akses</span></div>
        <div><strong>3</strong><span>Jalur presensi</span></div>
        <div><strong>1</strong><span>Sumber data</span></div>
      </section>

      <section className="lp-section" id="fitur">
        <p className="lp-num">01 — Fitur</p>
        <h2>Sepuluh modul, satu sumber data.</h2>
        <p className="lp-sub">
          Dari gerbang sekolah sampai rapor. Data cukup dimasukkan sekali, lalu setiap
          modul memakainya bersama — absensi mengalir ke rekap, nilai mengalir ke rapor,
          pendaftar PPDB menjadi akun siswa.
        </p>
        <div className="lp-cards">
          {FEATURES.map((f) => (
            <article className="lp-card" key={f.title}>
              <span className="lp-icon-chip"><ModuleIcon name={f.icon} /></span>
              <h3>{f.title}</h3>
              <p>{f.body}</p>
            </article>
          ))}
        </div>
      </section>

      <section className="lp-section" id="presensi">
        <p className="lp-num">02 — Metode Presensi</p>
        <h2>Mulai tanpa alat, tumbuh ke perangkat.</h2>
        <p className="lp-sub">
          Semua jalur presensi bermuara ke satu rekap. Sekolah boleh memulai dengan yang
          paling sederhana lalu menambah perangkat saat dirasa perlu.
        </p>
        <div className="lp-methods">
          {METHODS.map((m) => (
            <article className="lp-method" key={m.title}>
              <div className="lp-method-art"><MethodIllustration name={m.art} /></div>
              <div className="lp-method-body">
                <h3>{m.title}</h3>
                <p>{m.body}</p>
                <span className={`lp-tag ${m.status}`}>{m.label}</span>
              </div>
            </article>
          ))}
        </div>
      </section>

      <section className="lp-section" id="peran">
        <p className="lp-num">03 — Peran</p>
        <h2>Delapan peran, satu kebenaran data.</h2>
        <p className="lp-sub">
          Setiap orang hanya melihat yang menjadi tanggung jawabnya — dan setiap perubahan
          data penting meninggalkan jejak audit.
        </p>
        <div className="lp-roles">
          {ROLES.map((r) => (
            <div className="lp-role" key={r.name}>
              <span className="avatar">{r.initial}</span>
              <div>
                <strong>{r.name}</strong>
                <p>{r.desc}</p>
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className="lp-section" id="mulai">
        <p className="lp-num">04 — Cara Mulai</p>
        <h2>Dari percakapan ke sekolah penuh.</h2>
        <p className="lp-sub">
          Sekolah tidak perlu menyiapkan tim IT. Pilot dimulai dari dua kelas, bukan seluruh
          sekolah sekaligus.
        </p>
        <div className="lp-steps">
          {STEPS.map((s) => (
            <div className="lp-step" key={s.n}>
              <em>{s.n}</em>
              <h3>{s.title}</h3>
              <p>{s.body}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="lp-section" id="faq">
        <p className="lp-num">05 — Tanya Jawab</p>
        <h2>Pertanyaan yang paling sering masuk.</h2>
        <div className="lp-faq">
          {FAQS.map((f) => (
            <details key={f.q}>
              <summary>{f.q}</summary>
              <p>{f.a}</p>
            </details>
          ))}
        </div>
      </section>

      <section className="lp-cta">
        <h2>Coba langsung dengan akun pilot.</h2>
        <p>Beri tahu kami peran yang ingin Anda coba — kami siapkan akun dan data demo.</p>
        <div className="lp-hero-cta" style={{ justifyContent: "center" }}>
          <Link className="lp-btn" href="/login">Masuk Backoffice</Link>
          <a className="lp-btn ghost" href="#mulai">Minta Demo</a>
        </div>
      </section>

      <footer className="lp-footer">
        <div>
          <strong>SMART SCHOOL</strong>
          <p style={{ margin: "0.3rem 0 0", maxWidth: "44ch" }}>
            Sistem informasi sekolah terintegrasi buatan Indonesia — web, mobile, dan
            presensi modern dalam satu platform.
          </p>
        </div>
        <nav>
          <a href="#fitur">Fitur</a>
          <a href="#presensi">Presensi</a>
          <a href="#faq">Tanya Jawab</a>
          <Link href="/login">Masuk</Link>
        </nav>
        <p style={{ margin: 0 }}>© 2026 Smart School</p>
      </footer>
    </div>
  );
}
