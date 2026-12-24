import { useTheme } from "../theme/ThemeContext";

// Lightweight decorative snowfall (CSS-animated), festive theme only.
export default function Snow() {
  const { theme } = useTheme();
  if (theme !== "xmas") return null;
  const flakes = Array.from({ length: 24 });
  return (
    <div className="snow" aria-hidden="true">
      {flakes.map((_, i) => (
        <span
          key={i}
          style={{
            left: `${(i * 4.1) % 100}%`,
            animationDelay: `${(i % 8) * 1.1}s`,
            animationDuration: `${8 + (i % 5) * 2}s`,
            fontSize: `${10 + (i % 4) * 4}px`,
          }}
        >
          ❄
        </span>
      ))}
    </div>
  );
}
