import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { api } from "../api/client";
import type { Cart } from "../api/types";

// Anonymous/local cart: we keep {cartId, token} in localStorage (ADR-0015).
const KEY = "eneba_cart";

interface StoredIds {
  cartId: number;
  token: string;
}

function load(): StoredIds | null {
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? (JSON.parse(raw) as StoredIds) : null;
  } catch {
    return null;
  }
}

interface CartCtx {
  cart: Cart | null;
  itemCount: number;
  add: (listingId: number, qty: number) => Promise<void>;
  update: (itemId: number, qty: number) => Promise<void>;
  remove: (itemId: number) => Promise<void>;
  refresh: () => Promise<void>;
}

const Ctx = createContext<CartCtx | null>(null);

export function CartProvider({ children }: { children: ReactNode }) {
  const [cart, setCart] = useState<Cart | null>(null);
  const [ids, setIds] = useState<StoredIds | null>(load);

  // Load an existing cart on first mount; drop it if the server forgot it.
  useEffect(() => {
    if (!ids) return;
    api.getCart(ids.cartId, ids.token).then(setCart).catch(() => {
      localStorage.removeItem(KEY);
      setIds(null);
      setCart(null);
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function ensure(): Promise<StoredIds> {
    if (ids) return ids;
    const created = await api.createCart();
    const next = { cartId: created.cartId, token: created.token };
    localStorage.setItem(KEY, JSON.stringify(next));
    setIds(next);
    return next;
  }

  async function add(listingId: number, qty: number) {
    const v = await ensure();
    setCart(await api.addItem(v.cartId, v.token, listingId, qty));
  }
  async function update(itemId: number, qty: number) {
    if (!ids) return;
    setCart(await api.updateItem(ids.cartId, ids.token, itemId, qty));
  }
  async function remove(itemId: number) {
    if (!ids) return;
    setCart(await api.removeItem(ids.cartId, ids.token, itemId));
  }
  async function refresh() {
    if (!ids) {
      setCart(null);
      return;
    }
    setCart(await api.getCart(ids.cartId, ids.token));
  }

  return (
    <Ctx.Provider value={{ cart, itemCount: cart?.itemCount ?? 0, add, update, remove, refresh }}>
      {children}
    </Ctx.Provider>
  );
}

export function useCart(): CartCtx {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useCart must be used inside CartProvider");
  return ctx;
}
