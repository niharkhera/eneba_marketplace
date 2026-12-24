import type { Cart, Filters, Listing, Page, ProductDetail } from "./types";

const BASE =
  import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080/api/v1";

// Thrown on any non-2xx response, carrying the backend error code.
export class HttpError extends Error {
  code: string;
  status: number;
  available?: number;
  constructor(status: number, code: string, message: string, available?: number) {
    super(message);
    this.status = status;
    this.code = code;
    this.available = available;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(BASE + path, {
    headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
    ...init,
  });
  const text = await res.text();
  const body = text ? JSON.parse(text) : {};
  if (!res.ok) {
    const err = body.error ?? {};
    throw new HttpError(res.status, err.code ?? "error", err.message ?? res.statusText, body.available);
  }
  return body as T;
}

// Build a query string from catalog/search filter params.
export function buildQuery(params: Record<string, string | string[] | number | undefined>): string {
  const q = new URLSearchParams();
  for (const [key, val] of Object.entries(params)) {
    if (val === undefined || val === "") continue;
    if (Array.isArray(val)) val.forEach((v) => q.append(key, v));
    else q.append(key, String(val));
  }
  const s = q.toString();
  return s ? `?${s}` : "";
}

export type CatalogParams = Record<string, string | string[] | number | undefined>;

export const api = {
  getProducts: (params: CatalogParams) => request<Page>(`/products${buildQuery(params)}`),
  getFilters: () => request<Filters>(`/filters`),
  search: (params: CatalogParams) => request<Page>(`/search${buildQuery(params)}`),
  trending: (limit = 6) =>
    request<{ items: { term: string; score: number }[] }>(`/search/trending${buildQuery({ limit })}`),
  getProduct: (tag: string) => request<ProductDetail>(`/products/${encodeURIComponent(tag)}`),
  getListings: (tag: string, sort?: string) =>
    request<{ items: Listing[]; total: number }>(`/products/${encodeURIComponent(tag)}/listings${buildQuery({ sort })}`),

  createCart: (listingId?: number, quantity?: number) =>
    request<{ cartId: number; token: string }>(`/carts`, {
      method: "POST",
      body: JSON.stringify(listingId ? { listingId, quantity } : {}),
    }),
  getCart: (cartId: number, token: string) =>
    request<Cart>(`/carts/${cartId}`, { headers: { "X-Cart-Token": token } }),
  addItem: (cartId: number, token: string, listingId: number, quantity: number) =>
    request<Cart>(`/carts/${cartId}/items`, {
      method: "POST",
      headers: { "X-Cart-Token": token },
      body: JSON.stringify({ listingId, quantity }),
    }),
  updateItem: (cartId: number, token: string, itemId: number, quantity: number) =>
    request<Cart>(`/carts/${cartId}/items/${itemId}`, {
      method: "PATCH",
      headers: { "X-Cart-Token": token },
      body: JSON.stringify({ quantity }),
    }),
  removeItem: (cartId: number, token: string, itemId: number) =>
    request<Cart>(`/carts/${cartId}/items/${itemId}`, {
      method: "DELETE",
      headers: { "X-Cart-Token": token },
    }),
};
