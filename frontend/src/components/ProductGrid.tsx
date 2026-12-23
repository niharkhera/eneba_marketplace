import type { ProductSummary } from "../api/types";
import ProductCard from "./ProductCard";

interface Props {
  items: ProductSummary[];
  loading: boolean;
  error?: string;
}

export default function ProductGrid({ items, loading, error }: Props) {
  if (loading) return <div className="state">Loading…</div>;
  if (error) return <div className="state">{error}</div>;
  if (items.length === 0) return <div className="state">No products match your filters.</div>;
  return (
    <div className="grid">
      {items.map((p) => (
        <ProductCard key={p.id} p={p} />
      ))}
    </div>
  );
}
