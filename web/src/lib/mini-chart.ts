// Geometry of the small charts of the start page (components/overview/LineChart.tsx).

export type Values = readonly (number | null)[];

/** The next round number at or above v: 1, 2, 2.5 or 5 times a power of ten, or of 1024 for bytes. */
export function niceMax(v: number, bytes = false): number {
  if (!(v > 0) || !Number.isFinite(v)) return 1;
  const unit = bytes ? 1024 ** Math.floor(Math.log(Math.max(1, v)) / Math.log(1024)) : 1;
  const x = v / unit;
  const pow = 10 ** Math.floor(Math.log10(x));
  const step = [1, 2, 2.5, 5, 10].find((s) => s * pow >= x * 0.999) ?? 10;
  return step * pow * unit;
}

export function extent(all: readonly Values[]): [number, number] | undefined {
  let lo = Infinity;
  let hi = -Infinity;
  for (const values of all)
    for (const v of values)
      if (v !== null && Number.isFinite(v)) {
        lo = Math.min(lo, v);
        hi = Math.max(hi, v);
      }
  return lo <= hi ? [lo, hi] : undefined;
}

const f = (n: number) => n.toFixed(1);

/** The line through the values; a missing value is a gap and not zero. A value alone between two gaps is a dot (a line of no length). */
export function linePath(values: Values, x: (i: number) => number, y: (v: number) => number): string {
  let d = "";
  let open = false;
  values.forEach((v, i) => {
    if (v === null) {
      open = false;
      return;
    }
    d += `${open ? "L" : "M"}${f(x(i))} ${f(y(v))}`;
    if (!open && (i + 1 >= values.length || values[i + 1] === null)) d += `l0.01 0`;
    open = true;
  });
  return d;
}

/** The area between two lines, one piece for each stretch without a gap. */
export function bandPath(low: Values, high: Values, x: (i: number) => number, y: (v: number) => number): string {
  let d = "";
  for (let i = 0; i < low.length; i++) {
    if (low[i] == null || high[i] == null) continue;
    let end = i;
    while (end + 1 < low.length && low[end + 1] != null && high[end + 1] != null) end++;
    const top: string[] = [];
    const bottom: string[] = [];
    for (let j = i; j <= end; j++) {
      top.push(`${f(x(j))} ${f(y(high[j]!))}`);
      bottom.unshift(`${f(x(j))} ${f(y(low[j]!))}`);
    }
    d += `M${[...top, ...bottom].join("L")}Z`;
    i = end;
  }
  return d;
}

export function lastValue(values: Values): number | null {
  for (let i = values.length - 1; i >= 0; i--) if (values[i] != null) return values[i]!;
  return null;
}

export const highest = (values: Values): number | null => extent([values])?.[1] ?? null;
