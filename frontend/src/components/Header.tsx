import { useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { useCart } from "../cart/CartContext";

export default function Header() {
  const [params] = useSearchParams();
  const [q, setQ] = useState(params.get("q") ?? "");
  const navigate = useNavigate();
  const { itemCount } = useCart();

  function submit(e: FormEvent) {
    e.preventDefault();
    const t = q.trim();
    navigate(t ? `/search?q=${encodeURIComponent(t)}` : "/");
  }

  return (
    <header className="header">
      <div className="container header-inner">
        <Link to="/" className="logo">
          en<span>e</span>ba
        </Link>
        <form className="search-box" onSubmit={submit}>
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Search for games, gift cards…"
            aria-label="Search"
          />
          <button type="submit">Search</button>
        </form>
        <Link to="/cart" className="cart-link">
          Cart
          {itemCount > 0 && <span className="cart-badge">{itemCount}</span>}
        </Link>
      </div>
    </header>
  );
}
