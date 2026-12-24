import { useEffect, useMemo, useState } from "react";
import { Link, useLocation, useSearchParams } from "react-router-dom";
import { api } from "../api/client";
import type { Filters, Page } from "../api/types";
import FilterRail, { EMPTY_SELECTION, type Selection } from "../components/FilterRail";
import ProductGrid from "../components/ProductGrid";

const PAGE_SIZE = 12;

// One view serves both /catalog and /search (ADR-0014). Search mode adds `q`.
export default function CatalogSearch() {
  const location = useLocation();
  const [params] = useSearchParams();
  const q = params.get("q") ?? "";
  const isSearch = location.pathname === "/search";

  const [filters, setFilters] = useState<Filters | null>(null);
  const [sel, setSel] = useState<Selection>(EMPTY_SELECTION);
  const [sort, setSort] = useState("newest");
  const [page, setPage] = useState(1);
  const [data, setData] = useState<Page | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string>();
  const [jump, setJump] = useState(""); // editable "go to page" box

  useEffect(() => {
    api.getFilters().then(setFilters).catch(() => {});
  }, []);

  // Any input change resets to page 1.
  useEffect(() => {
    setPage(1);
  }, [q, sort, sel]);

  const queryParams = useMemo(
    () => ({
      q: isSearch ? q : undefined,
      platform: sel.platforms,
      category: sel.categories,
      region: sel.regions,
      priceMin: sel.priceMin,
      priceMax: sel.priceMax,
      sort,
      page,
      pageSize: PAGE_SIZE,
    }),
    [isSearch, q, sel, sort, page]
  );

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError(undefined);
    const run = isSearch ? api.search(queryParams) : api.getProducts(queryParams);
    run
      .then((d) => active && (setData(d), setLoading(false)))
      .catch((e) => active && (setError(e.message ?? "Failed to load"), setLoading(false)));
    return () => {
      active = false;
    };
  }, [isSearch, queryParams]);

  const total = data?.total ?? 0;
  const pages = Math.max(1, Math.ceil(total / PAGE_SIZE));
  const heading = isSearch ? `Results for “${q}”` : "All products";

  function commitJump() {
    const n = parseInt(jump, 10);
    setJump("");
    if (!isNaN(n)) setPage(Math.min(pages, Math.max(1, n)));
  }

  return (
    <div className="catalog-layout">
      <FilterRail filters={filters} sel={sel} onChange={setSel} />
      <section>
        <div className="toolbar">
          <div>
            <h1 style={{ margin: 0, fontSize: "2.4rem" }}>{heading}</h1>
            <div className="muted">
              {total} product{total === 1 ? "" : "s"}
            </div>
          </div>
          <label className="muted">
            Sort{" "}
            <select value={sort} onChange={(e) => setSort(e.target.value)}>
              <option value="newest">Newest</option>
              <option value="price_asc">Price: low to high</option>
              <option value="price_desc">Price: high to low</option>
              <option value="name">Name A–Z</option>
            </select>
          </label>
        </div>

        {isSearch && data?.suggestion && (
          <div className="banner">
            Did you mean{" "}
            <Link to={`/search?q=${encodeURIComponent(data.suggestion)}`}>{data.suggestion}</Link>?
          </div>
        )}

        <ProductGrid items={data?.items ?? []} loading={loading} error={error} />

        {pages > 1 && (
          <div className="toolbar" style={{ marginTop: "2rem", justifyContent: "center", gap: "1.2rem" }}>
            <button className="btn btn-ghost" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
              Prev
            </button>
            <span className="muted" style={{ display: "inline-flex", alignItems: "center", gap: "0.6rem" }}>
              Page
              <input
                className="page-jump"
                type="number"
                min={1}
                max={pages}
                aria-label="Go to page"
                value={jump !== "" ? jump : String(page)}
                onChange={(e) => setJump(e.target.value)}
                onBlur={commitJump}
                onKeyDown={(e) => {
                  if (e.key === "Enter") (e.target as HTMLInputElement).blur();
                }}
              />
              / {pages}
            </span>
            <button className="btn btn-ghost" disabled={page >= pages} onClick={() => setPage((p) => p + 1)}>
              Next
            </button>
          </div>
        )}
      </section>
    </div>
  );
}
