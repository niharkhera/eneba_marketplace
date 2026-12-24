import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { api, HttpError } from "../api/client";
import type { Listing, ProductDetail } from "../api/types";
import { useCart } from "../cart/CartContext";
import { money } from "../format";

export default function Product() {
  const { tag = "" } = useParams();
  const [p, setP] = useState<ProductDetail | null>(null);
  const [listings, setListings] = useState<Listing[]>([]);
  const [sort, setSort] = useState("price_asc");
  const [active, setActive] = useState(0);
  const [loading, setLoading] = useState(true);
  const [notFound, setNotFound] = useState(false);
  const [msg, setMsg] = useState<string>();
  const [isError, setIsError] = useState(false);
  const [adding, setAdding] = useState(false);
  const { cart, add } = useCart();

  // How many of a given listing are already in the cart (drives the live "remaining").
  const inCart = (listingId: number) => cart?.items.find((i) => i.listingId === listingId)?.quantity ?? 0;

  // Auto-dismiss the add-to-cart confirmation after a few seconds. A new add resets
  // the timer, so rapid adds each still flash feedback. Errors stay until the next action.
  useEffect(() => {
    if (!msg || isError) return;
    const t = window.setTimeout(() => setMsg(undefined), 3000);
    return () => window.clearTimeout(t);
  }, [msg, isError]);

  useEffect(() => {
    setLoading(true);
    setNotFound(false);
    setActive(0);
    api
      .getProduct(tag)
      .then(setP)
      .catch((e) => {
        if (e instanceof HttpError && e.status === 404) setNotFound(true);
      })
      .finally(() => setLoading(false));
  }, [tag]);

  useEffect(() => {
    api.getListings(tag, sort).then((r) => setListings(r.items)).catch(() => {});
  }, [tag, sort]);

  async function buy(listingId: number) {
    if (adding) return; // guard against double-click races
    setAdding(true);
    setMsg(undefined);
    const next = inCart(listingId) + 1;
    try {
      await add(listingId, 1);
      setIsError(false);
      setMsg(`Added ✓ — ${next} now in your cart`);
    } catch (e) {
      setIsError(true);
      if (e instanceof HttpError) {
        setMsg(e.code === "insufficient_stock" ? `Only ${e.available} left in stock` : e.message);
      } else {
        setMsg("Something went wrong");
      }
    } finally {
      setAdding(false);
    }
  }

  if (loading) return <div className="state">Loading…</div>;
  if (notFound || !p)
    return (
      <div className="state">
        Product not found. <Link to="/">Back to catalog</Link>
      </div>
    );

  return (
    <div>
      <div style={{ marginBottom: "1.6rem" }}>
        <Link to="/" className="muted">
          ← Back to catalog
        </Link>
      </div>

      <div className="product-layout">
        <div className="gallery">
          <img src={p.images[active] ?? p.images[0]} alt={p.title} />
          {p.images.length > 1 && (
            <div className="thumbs">
              {p.images.map((src, i) => (
                <img
                  key={i}
                  src={src}
                  className={i === active ? "active" : ""}
                  onClick={() => setActive(i)}
                  alt=""
                />
              ))}
            </div>
          )}
        </div>

        <div>
          <span className="pill">{p.platform}</span>
          {p.category && <> <span className="pill">{p.category}</span></>}
          <h1 style={{ marginTop: "1.2rem" }}>{p.title}</h1>
          <p className="muted">{p.description}</p>
          <div className="from muted">from</div>
          <div className="price" style={{ fontSize: "3.2rem", fontWeight: 800 }}>
            {money(p.lowestPrice, p.currency)}
          </div>
          <div className="muted">
            {p.listingsCount} seller offer{p.listingsCount === 1 ? "" : "s"}
          </div>
        </div>
      </div>

      <div className="listings">
        <div className="toolbar">
          <h2 style={{ margin: 0 }}>Seller offers</h2>
          <label className="muted">
            Sort{" "}
            <select value={sort} onChange={(e) => setSort(e.target.value)}>
              <option value="price_asc">Price: low to high</option>
              <option value="price_desc">Price: high to low</option>
            </select>
          </label>
        </div>

        {msg && <div className={`banner ${isError ? "error-banner" : ""}`}>{msg}</div>}

        {listings.map((l) => {
          const have = inCart(l.listingId);
          const remaining = l.stock - have;
          return (
            <div className="listing-row" key={l.listingId}>
              <div>
                <strong>{l.seller.name}</strong>{" "}
                <span className="muted">
                  ★ {l.seller.rating} ({l.seller.ratingCount})
                </span>
                <div className="muted">Region: {l.region}</div>
              </div>
              <div className="muted">
                {l.stock > 0 ? `${remaining} of ${l.stock} left` : "Out of stock"}
                {have > 0 && <div style={{ color: "var(--success)" }}>{have} in cart</div>}
              </div>
              <div className="price" style={{ fontWeight: 800 }}>
                {money(l.price, l.currency)}
              </div>
              <button className="btn btn-cta" disabled={remaining <= 0 || adding} onClick={() => buy(l.listingId)}>
                {remaining <= 0 ? (l.stock > 0 ? "Max in cart" : "Sold out") : "Add to cart"}
              </button>
            </div>
          );
        })}
        {listings.length === 0 && <div className="state">No offers available.</div>}
      </div>
    </div>
  );
}
