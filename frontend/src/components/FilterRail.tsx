import type { Filters } from "../api/types";

export interface Selection {
  platforms: string[];
  categories: string[];
  regions: string[];
  priceMin: string;
  priceMax: string;
}

export const EMPTY_SELECTION: Selection = {
  platforms: [],
  categories: [],
  regions: [],
  priceMin: "",
  priceMax: "",
};

function toggle(arr: string[], v: string): string[] {
  return arr.includes(v) ? arr.filter((x) => x !== v) : [...arr, v];
}

interface Props {
  filters: Filters | null;
  sel: Selection;
  onChange: (s: Selection) => void;
}

export default function FilterRail({ filters, sel, onChange }: Props) {
  if (!filters) return <aside className="rail"><div className="muted">Loading filters…</div></aside>;

  return (
    <aside className="rail">
      <div className="group">
        <h3>Platform</h3>
        {filters.platforms.map((p) => (
          <label key={p}>
            <input
              type="checkbox"
              checked={sel.platforms.includes(p)}
              onChange={() => onChange({ ...sel, platforms: toggle(sel.platforms, p) })}
            />
            {p}
          </label>
        ))}
      </div>

      <div className="group">
        <h3>Category</h3>
        {filters.categories.map((c) => (
          <label key={c.tag}>
            <input
              type="checkbox"
              checked={sel.categories.includes(c.tag)}
              onChange={() => onChange({ ...sel, categories: toggle(sel.categories, c.tag) })}
            />
            {c.name}
          </label>
        ))}
      </div>

      <div className="group">
        <h3>Region</h3>
        {filters.regions.map((r) => (
          <label key={r}>
            <input
              type="checkbox"
              checked={sel.regions.includes(r)}
              onChange={() => onChange({ ...sel, regions: toggle(sel.regions, r) })}
            />
            {r}
          </label>
        ))}
      </div>

      <div className="group">
        <h3>Price ({filters.priceRange.currency})</h3>
        <div style={{ display: "flex", gap: "0.8rem", alignItems: "center" }}>
          <input
            type="number"
            placeholder="min"
            value={sel.priceMin}
            onChange={(e) => onChange({ ...sel, priceMin: e.target.value })}
          />
          <span className="muted">–</span>
          <input
            type="number"
            placeholder="max"
            value={sel.priceMax}
            onChange={(e) => onChange({ ...sel, priceMax: e.target.value })}
          />
        </div>
      </div>
    </aside>
  );
}
