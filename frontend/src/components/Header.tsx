import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { api } from "../api/client";
import { useCart } from "../cart/CartContext";
import { useTheme } from "../theme/ThemeContext";

export default function Header() {
  const [params] = useSearchParams();
  const [q, setQ] = useState(params.get("q") ?? "");
  const [trending, setTrending] = useState<string[]>([]);
  const [open, setOpen] = useState(false);
  const blurTimer = useRef<number>();
  const navigate = useNavigate();
  const { itemCount } = useCart();
  const { theme, toggle } = useTheme();

  // Load the current trending searches. Called every time the dropdown opens so
  // scores reflect searches made since the page loaded (they change live).
  function loadTrending() {
    api.trending(6).then((r) => setTrending(r.items.map((i) => i.term))).catch(() => {});
  }
  useEffect(loadTrending, []);

  // Open the dropdown and refresh its contents. Used by both focus and click so it
  // reopens even when the input already had focus (e.g. right after pressing Enter).
  function openDropdown() {
    loadTrending();
    setOpen(true);
  }

  function go(term: string) {
    const t = term.trim();
    setOpen(false);
    navigate(t ? `/search?q=${encodeURIComponent(t)}` : "/");
  }

  function submit(e: FormEvent) {
    e.preventDefault();
    go(q);
  }

  return (
    <header className="header">
      <div className="container header-inner">
        <Link to="/" className="logo">
          en<span>e</span>ba
        </Link>

        <div className="search-wrap">
          <form className="search-box" onSubmit={submit}>
            <input
              value={q}
              onChange={(e) => setQ(e.target.value)}
              onFocus={openDropdown}
              onClick={openDropdown}
              onBlur={() => {
                blurTimer.current = window.setTimeout(() => setOpen(false), 150);
              }}
              placeholder="Type “cyberpnk” → get Cyberpunk 2077 (fuzzy search)"
              aria-label="Search"
            />
            <button type="submit">Search</button>
          </form>

          {open && trending.length > 0 && (
            <div className="search-dropdown" onMouseDown={() => window.clearTimeout(blurTimer.current)}>
              <div className="search-dropdown-head">🔥 Trending searches</div>
              {trending.map((term) => (
                <button key={term} type="button" className="search-dropdown-item" onClick={() => go(term)}>
                  {term}
                </button>
              ))}
            </div>
          )}
        </div>

        <button
          type="button"
          className="theme-toggle"
          onClick={toggle}
          title={theme === "xmas" ? "Holiday theme on — switch to standard" : "Switch to holiday theme"}
          aria-label="Toggle holiday theme"
        >
          {theme === "xmas" ? "🎄" : "❄"}
        </button>

        <Link to="/cart" className="cart-link">
          Cart
          {itemCount > 0 && <span className="cart-badge">{itemCount}</span>}
        </Link>
      </div>
    </header>
  );
}
