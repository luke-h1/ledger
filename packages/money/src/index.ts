export interface Position {
  assetId: string;
  amount: string;
  price: string;
  quote: string;
  value: string;
}

interface Scaled {
  digits: bigint;
  scale: number;
  negative: boolean;
}

function parseDecimal(raw: string): Scaled {
  const trimmed = raw.trim();

  if (!/^-?\d+(\.\d+)?$/.test(trimmed)) {
    throw new Error('invalid decimal');
  }

  const negative = trimmed.startsWith('-');
  const body = negative ? trimmed.slice(1) : trimmed;
  const [whole, frac = ''] = body.split('.');
  return { digits: BigInt(whole + frac), scale: frac.length, negative };
}

function formatDecimal(digits: bigint, scale: number, negative: boolean) {
  const sign = negative && digits !== 0n ? '-' : '';
  const text = digits.toString().padStart(scale + 1, '0');
  if (scale === 0) {
    return sign + text;
  }
  const cut = text.length - scale;
  const whole = text.slice(0, cut);
  const frac = text.slice(cut).replace(/0+$/, '');
  return frac.length === 0 ? sign + whole : `${sign}${whole}.${frac}`;
}

export function multiplyDecimal(left: string, right: string) {
  const a = parseDecimal(left);
  const b = parseDecimal(right);
  return formatDecimal(
    a.digits * b.digits,
    a.scale + b.scale,
    a.negative !== b.negative,
  );
}

export function markToMarket(
  balances: { asset_id: string; amount: string }[],
  prices: { asset_id: string; price: string; quote: string }[],
): Position[] {
  const byAsset = new Map(prices.map(row => [row.asset_id, row]));

  return balances.map(row => {
    const price = byAsset.get(row.asset_id);
    const quotePrice = price?.price ?? '0';
    return {
      assetId: row.asset_id,
      amount: row.amount,
      price: quotePrice,
      quote: price?.quote ?? '',
      value: multiplyDecimal(row.amount, quotePrice),
    };
  });
}
