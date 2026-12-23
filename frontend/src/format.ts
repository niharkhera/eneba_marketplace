const SYMBOL: Record<string, string> = { EUR: "€", USD: "$", GBP: "£" };

// Money arrives as a decimal string; we never do float math on it, just display.
export function money(amount: string, currency = "EUR"): string {
  const sym = SYMBOL[currency] ?? `${currency} `;
  return `${sym}${amount}`;
}
