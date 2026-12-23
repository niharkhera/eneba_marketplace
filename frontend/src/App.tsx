import { Routes, Route } from "react-router-dom";
import Header from "./components/Header";
import CatalogSearch from "./pages/CatalogSearch";
import Product from "./pages/Product";
import Cart from "./pages/Cart";

export default function App() {
  return (
    <>
      <Header />
      <main className="container page">
        <Routes>
          <Route path="/" element={<CatalogSearch />} />
          <Route path="/search" element={<CatalogSearch />} />
          <Route path="/product/:tag" element={<Product />} />
          <Route path="/cart" element={<Cart />} />
          <Route path="*" element={<div className="state">Page not found.</div>} />
        </Routes>
      </main>
    </>
  );
}
