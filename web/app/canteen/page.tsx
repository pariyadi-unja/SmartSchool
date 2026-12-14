"use client";

import { useState } from "react";
import { RequireAuth } from "@/lib/auth";
import { Shell } from "@/components/shell";
import { Badge, Field, Notice, Panel, useData, errMsg } from "@/components/ui";
import { api, todayISO } from "@/lib/api";

type Product = { id: string; name: string; price: number; stock: number; active: boolean };
type Sale = { id: string; total: number; paid_with: string; items: { name: string; qty: number; price: number }[]; sold_at: string };
type Student = { id: string; nis: string; full_name: string };

function CanteenPanel() {
  const products = useData<{ items: Product[] }>(() => api("/canteen/products"), "");
  const students = useData<{ items: Student[] }>(() => api("/students"), "");
  const [date, setDate] = useState(todayISO());
  const sales = useData<{ items: Sale[] }>(() => api(`/canteen/sales?date=${date}`), date);

  const [cart, setCart] = useState<Record<string, number>>({});
  const [paidWith, setPaidWith] = useState("cash");
  const [buyer, setBuyer] = useState("");
  const [productForm, setProductForm] = useState({ name: "", price: "", stock: 0 });
  const [notice, setNotice] = useState<{ kind: "ok" | "error"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const addToCart = (product: Product) => {
    if (product.stock <= 0) return;
    const next = (cart[product.id] ?? 0) + 1;
    if (next > product.stock) return;
    setCart({ ...cart, [product.id]: next });
  };

  const cartTotal = Object.entries(cart).reduce((sum, [id, qty]) => {
    const product = products.data?.items.find((p) => p.id === id);
    return sum + (product ? product.price * qty : 0);
  }, 0);

  const checkout = async () => {
    const items = Object.entries(cart)
      .filter(([, qty]) => qty > 0)
      .map(([product_id, qty]) => ({ product_id, qty }));
    if (items.length === 0) {
      setNotice({ kind: "error", text: "Keranjang kosong." });
      return;
    }
    setBusy(true);
    setNotice(null);
    try {
      const result = await api<{ sale: Sale }>("/canteen/sales", {
        method: "POST",
        body: { items, paid_with: paidWith, buyer_student_id: buyer },
      });
      setNotice({ kind: "ok", text: `Terjual Rp${result.sale.total.toLocaleString("id-ID")}.` });
      setCart({});
      setBuyer("");
      products.reload();
      sales.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const addProduct = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setNotice(null);
    try {
      await api("/canteen/products", { method: "POST", body: { ...productForm, price: Number(productForm.price) } });
      setProductForm({ name: "", price: "", stock: 0 });
      setNotice({ kind: "ok", text: "Produk ditambahkan." });
      products.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    } finally {
      setBusy(false);
    }
  };

  const restock = async (id: string, current: number) => {
    const input = window.prompt("Tambah stok berapa?", "10");
    if (!input) return;
    try {
      await api(`/canteen/products/${id}`, { method: "PATCH", body: { add_stock: Number(input) } });
      products.reload();
    } catch (err) {
      setNotice({ kind: "error", text: errMsg(err) });
    }
  };

  const dailyTotal = (sales.data?.items ?? []).reduce((sum, s) => sum + s.total, 0);

  return (
    <>
      <Panel title="Kasir">
        <div className="cards" style={{ marginBottom: "1rem" }}>
          {(products.data?.items ?? []).filter((p) => p.active).map((product) => (
            <button
              key={product.id}
              className="card"
              style={{ textAlign: "left", cursor: product.stock > 0 ? "pointer" : "not-allowed", opacity: product.stock > 0 ? 1 : 0.5 }}
              onClick={() => addToCart(product)}
              onContextMenu={(e) => { e.preventDefault(); restock(product.id, product.stock); }}
              title="Klik untuk tambah ke keranjang · klik kanan untuk tambah stok"
            >
              <p style={{ margin: 0, fontWeight: 650 }}>{product.name}</p>
              <p className="muted" style={{ margin: "0.2rem 0" }}>Rp{product.price.toLocaleString("id-ID")}</p>
              <Badge kind={product.stock > 0 ? "ok" : "bad"}>stok {product.stock}</Badge>
              {cart[product.id] ? <Badge kind="info">{cart[product.id]} di keranjang</Badge> : null}
            </button>
          ))}
          {(products.data?.items ?? []).length === 0 ? <p className="muted">Belum ada produk.</p> : null}
        </div>

        <div className="formGrid">
          <Field label="Total"><p style={{ margin: 0, fontSize: "1.3rem", fontWeight: 750 }}>Rp{cartTotal.toLocaleString("id-ID")}</p></Field>
          <Field label="Bayar">
            <select value={paidWith} onChange={(e) => setPaidWith(e.target.value)}>
              <option value="cash">Tunai</option>
              <option value="card">Kartu</option>
            </select>
          </Field>
          <Field label="Siswa (opsional)">
            <select value={buyer} onChange={(e) => setBuyer(e.target.value)}>
              <option value="">Tanpa nama</option>
              {(students.data?.items ?? []).map((s) => (
                <option key={s.id} value={s.id}>{s.nis} · {s.full_name}</option>
              ))}
            </select>
          </Field>
          <button className="btn" onClick={checkout} disabled={busy}>Bayar & simpan</button>
          <button className="btn ghost" onClick={() => setCart({})}>Kosongkan</button>
        </div>
        {notice ? <Notice kind={notice.kind}>{notice.text}</Notice> : null}
      </Panel>

      <Panel title={`Penjualan ${date} — Rp${dailyTotal.toLocaleString("id-ID")}`}>
        <div className="formGrid" style={{ marginBottom: "1rem" }}>
          <Field label="Tanggal"><input type="date" value={date} onChange={(e) => setDate(e.target.value)} /></Field>
        </div>
        <table>
          <thead><tr><th>Jam</th><th>Item</th><th>Total</th><th>Bayar</th></tr></thead>
          <tbody>
            {(sales.data?.items ?? []).map((sale) => (
              <tr key={sale.id}>
                <td className="muted">{sale.sold_at.slice(-5)}</td>
                <td>{sale.items.map((i) => `${i.name}×${i.qty}`).join(", ")}</td>
                <td>Rp{sale.total.toLocaleString("id-ID")}</td>
                <td>{sale.paid_with}</td>
              </tr>
            ))}
            {(sales.data?.items ?? []).length === 0 ? <tr><td colSpan={4} className="muted">Belum ada penjualan.</td></tr> : null}
          </tbody>
        </table>
      </Panel>

      <Panel title="Tambah produk">
        <form onSubmit={addProduct} className="formGrid">
          <Field label="Nama"><input value={productForm.name} onChange={(e) => setProductForm({ ...productForm, name: e.target.value })} required /></Field>
          <Field label="Harga (Rp)"><input type="number" min={1} value={productForm.price} onChange={(e) => setProductForm({ ...productForm, price: e.target.value })} required /></Field>
          <Field label="Stok awal"><input type="number" min={0} value={productForm.stock} onChange={(e) => setProductForm({ ...productForm, stock: Number(e.target.value) })} /></Field>
          <button className="btn" disabled={busy}>Tambah</button>
        </form>
      </Panel>
    </>
  );
}

export default function CanteenPage() {
  return (
    <RequireAuth>
      <Shell title="Kasir Kantin" subtitle="Penjualan & stok — harga dihitung server">
        <CanteenPanel />
      </Shell>
    </RequireAuth>
  );
}
