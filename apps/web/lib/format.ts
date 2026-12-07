const fiat = new Map<string, Intl.NumberFormat>();

export function formatMoney(value: string | number, quote = 'USD') {
  let format = fiat.get(quote);
  if (!format) {
    format = new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: quote,
    });
    fiat.set(quote, format);
  }
  return format.format(Number(value));
}

const amountFormat = new Intl.NumberFormat('en-US', {
  maximumFractionDigits: 8,
});

export function formatAmount(value: string) {
  return amountFormat.format(Number(value));
}

export function ticker(symbol: string) {
  return symbol.replace(/^FAKE/, '') || symbol;
}

export function formatDate(iso: string) {
  return new Date(iso).toLocaleString('en-US', {
    month: 'short',
    day: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
  });
}
