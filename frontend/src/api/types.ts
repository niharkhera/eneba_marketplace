// Mirrors the backend JSON shapes (money is always a decimal string + currency).

export interface ProductSummary {
  id: number;
  tag: string;
  title: string;
  cover: string;
  platform: string;
  category: string;
  lowestPrice: string;
  currency: string;
  listingsCount: number;
  matchScore?: number;
}

export interface Page {
  items: ProductSummary[];
  page: number;
  pageSize: number;
  total: number;
  query?: string;
  suggestion?: string;
}

export interface CategoryFilter {
  tag: string;
  name: string;
}

export interface Filters {
  platforms: string[];
  regions: string[];
  categories: CategoryFilter[];
  priceRange: { min: string; max: string; currency: string };
}

export interface ProductDetail {
  id: number;
  tag: string;
  title: string;
  description: string;
  platform: string;
  category: string;
  images: string[];
  attributes: Record<string, unknown>;
  lowestPrice: string;
  currency: string;
  listingsCount: number;
}

export interface Seller {
  id: number;
  handle: string;
  name: string;
  rating: string;
  ratingCount: number;
}

export interface Listing {
  listingId: number;
  seller: Seller;
  region: string;
  price: string;
  currency: string;
  stock: number;
}

export interface CartItem {
  cartItemId: number;
  listingId: number;
  productTitle: string;
  seller: string;
  unitPrice: string;
  quantity: number;
  lineTotal: string;
  currency: string;
}

export interface Cart {
  cartId: number;
  items: CartItem[];
  subtotal: string;
  currency: string;
  itemCount: number;
}

export interface ApiError {
  code: string;
  message: string;
}
