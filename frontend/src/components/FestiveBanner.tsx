import { useTheme } from "../theme/ThemeContext";

// Candy-stripe holiday banner (from the wireframe), shown only in the festive theme.
export default function FestiveBanner() {
  const { theme } = useTheme();
  if (theme !== "xmas") return null;
  return <div className="xmas-banner">❄ 🎄 Holiday Sale — festive deals on game keys &amp; gift cards ❄</div>;
}
