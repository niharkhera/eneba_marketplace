import { createContext, useContext, useEffect, useState, type ReactNode } from "react";

export type Theme = "eneba" | "xmas";
const KEY = "eneba_theme";

interface ThemeCtx {
  theme: Theme;
  toggle: () => void;
}

const Ctx = createContext<ThemeCtx | null>(null);

export function ThemeProvider({ children }: { children: ReactNode }) {
  // Default to the festive theme in season; the choice is remembered.
  const [theme, setTheme] = useState<Theme>(() => (localStorage.getItem(KEY) as Theme) || "xmas");

  useEffect(() => {
    document.documentElement.setAttribute("data-theme", theme);
    localStorage.setItem(KEY, theme);
  }, [theme]);

  const toggle = () => setTheme((t) => (t === "xmas" ? "eneba" : "xmas"));

  return <Ctx.Provider value={{ theme, toggle }}>{children}</Ctx.Provider>;
}

export function useTheme(): ThemeCtx {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useTheme must be used inside ThemeProvider");
  return ctx;
}
