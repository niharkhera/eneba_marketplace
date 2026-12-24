import { Link } from "react-router-dom";
import type { ProductSummary } from "../api/types";
import { money } from "../format";

export default function ProductCard({ p }: { p: ProductSummary }) {
  return (
    <Link to={`/product/${p.tag}`} className="card">
      <img src={p.cover} alt={p.title} loading="lazy" />
      <div className="card-body">
        <div className="platform">
          {p.platform}
          {p.category ? ` · ${p.category}` : ""}
        </div>
        <div className="title">{p.title}</div>
        <div className="price-row">
          <span className="from">from</span>
          <span className="price">{money(p.lowestPrice, p.currency)}</span>
        </div>
      </div>
    </Link>
  );
}
