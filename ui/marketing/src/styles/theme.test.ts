import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vite-plus/test';

const css = readFileSync(resolve(import.meta.dirname, 'main.css'), 'utf8');

function theme(name: string): Record<string, string> {
  const block = css.match(new RegExp(`name:\\s*["']${name}["'];([\\s\\S]*?)\\n\\}`))![1]!;
  return Object.fromEntries(
    [...block.matchAll(/(--[\w-]+):([^;]+);/g)].map(m => [m[1]!, m[2]!.trim()]),
  );
}

function linearRgb(oklch: string): [number, number, number] {
  const [l, c, h] = oklch
    .match(/oklch\(([\d.]+)(%?)\s+([\d.]+)\s+([\d.]+)\)/)!
    .slice(1)
    .reduce<number[]>((acc, v, i) => {
      if (i === 0) {
        acc.push(Number(v));
      } else if (i === 1) {
        acc[0] = v === '%' ? acc[0]! / 100 : acc[0]!;
      } else {
        acc.push(Number(v));
      }
      return acc;
    }, []) as [number, number, number];
  const a = c * Math.cos((h * Math.PI) / 180);
  const b = c * Math.sin((h * Math.PI) / 180);
  const l_ = (l + 0.3963377774 * a + 0.2158037573 * b) ** 3;
  const m_ = (l - 0.1055613458 * a - 0.0638541728 * b) ** 3;
  const s_ = (l - 0.0894841775 * a - 1.291485548 * b) ** 3;
  const clamp = (v: number) => Math.min(1, Math.max(0, v));
  const r = clamp(4.0767416621 * l_ - 3.3077115913 * m_ + 0.2309699292 * s_);
  const g = clamp(-1.2684380046 * l_ + 2.6097574011 * m_ - 0.3413193965 * s_);
  const bl = clamp(-0.0041960863 * l_ - 0.7034186147 * m_ + 1.707614701 * s_);
  return [r, g, bl];
}

const toLum = ([r, g, b]: number[]) => 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
const encode = (v: number) => (v <= 0.0031308 ? 12.92 * v : 1.055 * v ** (1 / 2.4) - 0.055);
const decode = (v: number) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4);

function luminance(oklch: string): number {
  return toLum(linearRgb(oklch));
}

function overLuminance(fg: string, alpha: number, bg: string): number {
  const [f, b] = [linearRgb(fg), linearRgb(bg)];
  return toLum(f.map((v, i) => decode(alpha * encode(v) + (1 - alpha) * encode(b[i]!))));
}

function contrast(a: string, b: string): number {
  const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p) as [number, number];
  return (x + 0.05) / (y + 0.05);
}

const pairs: [string, string][] = [
  ['--color-base-content', '--color-base-100'],
  ['--color-base-content', '--color-base-200'],
  ['--color-primary-content', '--color-primary'],
  ['--color-primary', '--color-base-100'],
  ['--color-primary', '--color-base-200'],
  ['--color-accent-content', '--color-accent'],
  ['--color-neutral-content', '--color-neutral'],
  ['--teal-soft', '--color-neutral'],
  ['--color-info', '--color-base-100'],
  ['--color-success', '--color-base-100'],
  ['--color-error', '--color-base-100'],
  ['--color-success-content', '--color-success'],
  ['--color-warning-content', '--color-warning'],
];

describe.each(['site-light', 'site-dark'])('%s theme', (name) => {
  it.each(pairs)('%s on %s has 4.5:1 contrast', (fg, bg) => {
    const t = theme(name);
    expect(contrast(t[fg]!, t[bg]!)).toBeGreaterThanOrEqual(4.5);
  });
});

describe.each(['site-light', 'site-dark'])('%s inactive hero tab', (name) => {
  it('keeps base-content/70 on base-200 at 4.5:1', () => {
    const t = theme(name);
    const fg = overLuminance(t['--color-base-content']!, 0.7, t['--color-base-200']!);
    const bg = luminance(t['--color-base-200']!);
    const [x, y] = [fg, bg].sort((p, q) => q - p) as [number, number];
    expect((x + 0.05) / (y + 0.05)).toBeGreaterThanOrEqual(4.5);
  });
});
