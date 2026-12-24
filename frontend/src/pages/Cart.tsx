import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { HttpError } from "../api/client";
import { useCart } from "../cart/CartContext";
import { money } from "../format";

export default function Cart() {
  const { cart, update, remove, refresh } = useCart();
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState<string>();
  // Per-row draft text so the quantity box can be typed into freely before committing.
  const [draft, setDraft] = useState<Record<number, string>>({});

  useEffect(() => {
    refresh().catch(() => {});
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function change(itemId: number, qty: number) {
    setBusy(true);
    setMsg(undefined);
    try {
      await update(itemId, qty);
    } catch (e) {
      if (e instanceof HttpError && e.code === "insufficient_stock") setMsg(`Only ${e.available} available`);
      else setMsg("Update failed");
    } finally {
      setBusy(false);
    }
  }

  // Commit a typed quantity: blank/invalid resets to the current value; <=0 removes the line.
  function commitDraft(itemId: number, current: number) {
    const raw = draft[itemId];
    setDraft((d) => {
      const next = { ...d };
      delete next[itemId];
      return next;
    });
    if (raw === undefined) return;
    const n = parseInt(raw, 10);
    if (isNaN(n) || n === current) return;
    change(itemId, n);
  }

  if (!cart || cart.items.length === 0) {
    return (
      <div className="state">
        <h1>Your cart is empty</h1>
        <p>Find great deals in the catalog.</p>
        <Link className="btn btn-cta" to="/">
          Browse catalog
        </Link>
      </div>
    );
  }

  return (
    <div>
      <h1>Your cart</h1>
      {msg && <div className="banner error-banner">{msg}</div>}

      <div className="cart-layout">
        <div>
          {cart.items.map((it) => (
            <div className="cart-row" key={it.cartItemId}>
              <div>
                <strong>{it.productTitle}</strong>
                <div className="muted">
                  Sold by {it.seller} · {money(it.unitPrice, it.currency)} each
                </div>
              </div>
              <div className="qty">
                <button disabled={busy} onClick={() => change(it.cartItemId, it.quantity - 1)}>
                  −
                </button>
                <input
                  type="number"
                  min={1}
                  inputMode="numeric"
                  aria-label={`Quantity for ${it.productTitle}`}
                  value={draft[it.cartItemId] ?? String(it.quantity)}
                  disabled={busy}
                  onChange={(e) => setDraft((d) => ({ ...d, [it.cartItemId]: e.target.value }))}
                  onBlur={() => commitDraft(it.cartItemId, it.quantity)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") (e.target as HTMLInputElement).blur();
                  }}
                />
                <button disabled={busy} onClick={() => change(it.cartItemId, it.quantity + 1)}>
                  +
                </button>
              </div>
              <div style={{ textAlign: "right" }}>
                <div className="price" style={{ fontWeight: 800 }}>
                  {money(it.lineTotal, it.currency)}
                </div>
                <button
                  className="muted"
                  style={{ background: "none", border: "none", cursor: "pointer", textDecoration: "underline" }}
                  disabled={busy}
                  onClick={() => remove(it.cartItemId)}
                >
                  Remove
                </button>
              </div>
            </div>
          ))}
        </div>

        <aside className="summary">
          <h2 style={{ marginTop: 0 }}>Summary</h2>
          <div className="line">
            <span className="muted">Items</span>
            <span>{cart.itemCount}</span>
          </div>
          <div className="line total">
            <span>Total</span>
            <span>{money(cart.subtotal, cart.currency)}</span>
          </div>
          <button className="btn btn-cta" style={{ width: "100%", marginTop: "1.6rem" }} disabled>
            Checkout (coming soon)
          </button>
          <p className="muted" style={{ fontSize: "1.2rem", textAlign: "center" }}>
            Checkout &amp; payment are a later phase.
          </p>
        </aside>
      </div>
    </div>
  );
}
