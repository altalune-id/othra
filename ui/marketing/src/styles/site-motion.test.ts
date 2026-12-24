import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vite-plus/test';

interface Rule {
  selector: string;
  body: string;
  context: string[];
}

const css = readFileSync(resolve(import.meta.dirname, 'site-motion.css'), 'utf8');

function parse(source: string): Rule[] {
  const src = source.replace(/\/\*[\s\S]*?\*\//g, '');
  const rules: Rule[] = [];
  const stack: { selector: string, start: number }[] = [];
  let mark = 0;
  for (let i = 0; i < src.length; i++) {
    const ch = src[i];
    if (ch === '{') {
      stack.push({ selector: src.slice(mark, i).trim(), start: i + 1 });
      mark = i + 1;
    } else if (ch === '}') {
      const open = stack.pop()!;
      const body = src.slice(open.start, i);
      if (!body.includes('{')) {
        rules.push({ selector: open.selector, body, context: stack.map(s => s.selector) });
      }
      mark = i + 1;
    }
  }
  return rules;
}

const rules = parse(css);
const styleRules = rules.filter(r => !r.context.some(c => c.startsWith('@keyframes')));
const unquote = (s: string) => s.replace(/["']/g, '');

function selectors(rule: Rule): string[] {
  return rule.selector
    .split(/,(?![^(]*\))/)
    .map(s => unquote(s.replace(/\s+/g, ' ').replace(/\(\s*/g, '(').replace(/\s*\)/g, ')').replace(/\s*,\s*/g, ',').trim()));
}

function isList(selector: string): string[] {
  const match = selector.match(/:is\(([^)]*)\)/);
  return match ? match[1]!.split(',').map(s => s.trim()) : [];
}

function lastClasses(selector: string): string[] {
  const last = selector.trim().split(/\s+/).pop()!;
  return [...last.matchAll(/\.[\w-]+/g)].map(m => m[0]);
}

const animated = styleRules.filter(r => /animation:\s*(?!none)[\w-]/.test(r.body));

describe('site-motion.css', () => {
  it('runs the hero keyframes only under .is-running', () => {
    const gated = animated.filter(r => /\b(?:tab-progress|frame-in|pill-issue|claim-fill)\b/.test(r.body));
    expect(gated.length).toBe(4);
    for (const rule of gated) {
      for (const selector of selectors(rule)) {
        expect(selector, selector).toContain('.is-running');
      }
    }
  });

  it('pauses every animated class off-screen', () => {
    const pause = styleRules.find(r => unquote(r.selector).startsWith('[data-inview=false]') && r.body.includes('animation-play-state: paused'));
    expect(pause).toBeDefined();
    const paused = isList(selectors(pause!)[0]!);
    for (const rule of animated) {
      for (const selector of selectors(rule)) {
        expect(lastClasses(selector).some(c => paused.includes(c)), selector).toBe(true);
      }
    }
  });

  it('lists the same classes in both reduced-motion forms', () => {
    const forced = styleRules
      .filter(r => r.context.length === 0)
      .flatMap(selectors)
      .filter(s => s.startsWith(':root[data-motion=reduce]'))
      .map(s => s.replace(':root[data-motion=reduce]', '').trim());
    const media = styleRules
      .filter(r => r.context.some(c => c.includes('prefers-reduced-motion')))
      .flatMap(selectors)
      .filter(s => s.startsWith(':root:not([data-motion=full])'))
      .map(s => s.replace(':root:not([data-motion=full])', '').trim());
    expect(forced.length).toBeGreaterThan(0);
    expect(media.sort()).toEqual(forced.sort());
    const reduced = forced.find(s => s.includes('.card-frame'))!;
    expect(isList(reduced)).toContain('.portal-row');
  });

  it('keeps opacity at 0.8 or more outside leaving states and keyframe start or exit frames', () => {
    const low = (body: string) => [...body.matchAll(/opacity:\s*([\d.]+)/g)].some(m => Number(m[1]) < 0.8);
    for (const rule of styleRules) {
      if (selectors(rule).every(s => s.includes('.is-leaving'))) {
        continue;
      }
      expect(low(rule.body), rule.selector).toBe(false);
    }
    for (const rule of rules.filter(r => r.context.some(c => c.startsWith('@keyframes')))) {
      const name = rule.context.find(c => c.startsWith('@keyframes'))!.split(/\s+/)[1]!;
      if (['from', '0%'].includes(rule.selector) || name.endsWith('-out')) {
        continue;
      }
      expect(low(rule.body), `${name} ${rule.selector}`).toBe(false);
    }
  });
});
