import type { SiteCopy } from './types';
import { describe, expect, it } from 'vite-plus/test';
import { copy } from '.';
import { site } from '../site';

const ctas = {
  en: { primary: 'Open the console', github: 'View on GitHub', copied: 'Copied ✓' },
  id: { primary: 'Buka konsol', github: 'Lihat di GitHub', copied: 'Tersalin ✓' },
};

const ai = {
  en: {
    title: 'Run Othra by chatting with your AI.',
    body: 'Ask your AI to add sign-in to your app or revoke a user\'s access.',
    ask: 'Just ask',
    names: ['Claude', 'your AI'],
    cta: 'Add to your AI',
    trust: 'You sign in; your password never goes to the AI.',
  },
  id: {
    title: 'Kelola Othra cukup dengan chat ke asisten AI Anda.',
    body: 'Minta asisten AI Anda menambahkan fitur masuk ke aplikasi atau mencabut akses pengguna.',
    ask: 'Cukup minta ke',
    names: ['Claude', 'asisten AI Anda'],
    cta: 'Tambahkan ke AI Anda',
    trust: 'Anda masuk sendiri; kata sandi tidak pernah diberikan ke AI.',
  },
};

const kept = {
  en: {
    prompt: 'Add Othra to Claude Code as an MCP server at https://othra.altalune.id/mcp, sign me in, then list my projects and the apps in each.',
    copy: 'Copy prompt',
    faq2q: 'Does it work with my AI app?',
    faq2a: 'Yes, through OAuth. AI apps that publish OAuth client metadata connect once you allow their host. For others, you register a client in the console.',
    branding: 'Your name, logo and color on every sign-in page, plus your own terms for end users to accept.',
  },
  id: {
    prompt: 'Tambahkan Othra ke Claude Code sebagai server MCP di https://othra.altalune.id/mcp, bantu saya masuk, lalu tampilkan proyek saya dan aplikasi di tiap proyek.',
    copy: 'Salin prompt',
    faq2q: 'Apakah bisa dipakai dengan aplikasi AI saya?',
    faq2a: 'Bisa, lewat OAuth. Aplikasi AI yang menerbitkan metadata klien OAuth terhubung setelah Anda mengizinkan host-nya. Untuk yang lain, daftarkan klien di konsol.',
    branding: 'Nama, logo, dan warna Anda di setiap halaman masuk, plus ketentuan Anda sendiri untuk disetujui pengguna.',
  },
};

function strings(value: unknown): string[] {
  if (typeof value === 'string') {
    return [value];
  }
  if (Array.isArray(value)) {
    return value.flatMap(strings);
  }
  if (value && typeof value === 'object') {
    return Object.values(value).flatMap(strings);
  }
  return [];
}

const aboveStandards: (keyof SiteCopy)[] = ['hero', 'apps', 'branding', 'portal', 'ai'];
const sectionTitles = (c: SiteCopy) => [c.apps.title, c.branding.title, c.portal.title, c.ai.title, c.standards.title, c.openSource.title, c.faq.title, c.finalCta.title];

describe.each(['en', 'id'] as const)('copy %s', (locale) => {
  const c = copy[locale];
  const k = kept[locale];

  it('fits the head limits', () => {
    expect(c.meta.title.length).toBeLessThanOrEqual(60);
    expect(c.meta.description.length).toBeLessThanOrEqual(155);
  });

  it('has 4 phrases and 9 FAQ items', () => {
    expect(c.hero.phrases).toHaveLength(4);
    expect(c.faq.items).toHaveLength(9);
  });

  it('uses the agreed CTA labels', () => {
    expect(c.hero.primaryCta).toBe(ctas[locale].primary);
    expect(c.nav.cta).toBe(ctas[locale].primary);
    expect(c.finalCta.cta).toBe(ctas[locale].primary);
    expect(c.hero.secondaryCta).toBe(ctas[locale].github);
    expect(c.finalCta.github).toBe(ctas[locale].github);
    expect(c.copyBar.copied).toBe(ctas[locale].copied);
  });

  it('uses the approved switch copy', () => {
    const sw = {
      en: {
        tabs: ['Chat app', 'Coding tool'],
        chatBody: 'In Claude\'s settings, open Connectors, add a custom connector and paste the link.',
        codingBody: 'Paste the prompt into Claude Code. It adds Othra and opens sign-in in your browser.',
        copyLink: 'Copy link',
        chatIdle: 'It may need a paid Claude plan.',
        chatDone: 'Now paste it in Connectors.',
        codingDone: 'Now paste it in Claude Code.',
      },
      id: {
        tabs: ['Aplikasi chat', 'Coding tool'],
        chatBody: 'Di pengaturan Claude, buka Konektor, tambahkan konektor kustom, lalu tempel tautannya.',
        codingBody: 'Tempel prompt ini di Claude Code. Othra langsung ditambahkan dan halaman masuk terbuka di browser.',
        copyLink: 'Salin tautan',
        chatIdle: 'Mungkin perlu paket Claude berbayar.',
        chatDone: 'Sekarang tempel di Konektor.',
        codingDone: 'Sekarang tempel di Claude Code.',
      },
    }[locale];
    expect(c.copyBar).toMatchObject(sw);
    expect(c.copyBar).not.toHaveProperty('inputLabel');
    expect(c.copyBar).not.toHaveProperty('hint');
  });

  it('offers one copy prompt that uses the MCP URL', () => {
    expect(c.copyBar.value).toBe(k.prompt);
    expect(c.copyBar.value).toContain(site.mcpUrl);
    expect(c.copyBar.copy).toBe(k.copy);
    expect(c.copyBar.manual).toBe(locale === 'en' ? 'Press Ctrl/⌘+C to copy' : 'Tekan Ctrl/⌘+C untuk menyalin');
  });

  it('keeps the agreed strings', () => {
    expect(c.faq.items[1]).toEqual({ q: k.faq2q, a: k.faq2a });
    expect(c.branding.body).toBe(k.branding);
  });

  it('keeps MCP and AI names out of the hero and every headline', () => {
    const quiet = [...strings(c.hero), ...strings(c.mocks.tabs), ...c.mocks.portal.apps, c.mocks.heroAlt, c.meta.title, c.meta.ogTitle, ...sectionTitles(c), ...c.nav.links.map(l => l.label)];
    expect(quiet.filter(s => /\bMCP\b|claude|chatgpt/i.test(s))).toEqual([]);
    expect(c.mocks.tabs.map(t => t.id)).toEqual(['apps', 'users']);
  });

  it('names the license and both ways to run Othra', () => {
    expect(c.openSource.license).toBe('Apache-2.0');
    expect(strings(c.openSource.selfHost)).toEqual(expect.arrayContaining([expect.stringContaining('ghcr.io/altalune-id/othra')]));
    for (const card of [c.openSource.cloud, c.openSource.selfHost]) {
      expect(card.items.length).toBeGreaterThanOrEqual(3);
    }
  });

  it('credits altalune.id with a year placeholder', () => {
    expect(c.footer.copyright).toBe('© {year} altalune.id');
  });

  it('uses the agreed AI section copy', () => {
    expect(c.ai).toMatchObject(ai[locale]);
    expect(c.ai.names.at(-1)).toBe(ai[locale].names.at(-1));
    expect(c.ai.names).not.toContain('Gemini');
    expect(c.ai.names).not.toContain('ChatGPT');
  });

  it('names MCP and OAuth only in the FAQ 2 answer and the token lifetime', () => {
    const { items, ...faq } = c.faq;
    const { badges: _, ...standards } = c.standards;
    const rest = { ...c, mocks: {}, standards, faq: { ...faq, items: items.filter((_, i) => i !== 1) }, copyBar: { ...c.copyBar, value: '' } };
    expect(strings(rest).filter(s => /\bMCP\b|OAuth/.test(s))).toEqual([c.faq.items[7]!.a]);
    expect(c.faq.items[1]!.q).not.toMatch(/\bMCP\b|OAuth/);
  });

  it('names AI assistants only in the rotator, the setup steps and the trademark note', () => {
    const { names: _n, ...ai } = c.ai;
    const { trademarks: _t, ...footer } = c.footer;
    const { value, chatBody, chatIdle, codingBody, codingDone, ...copyBar } = c.copyBar;
    for (const step of [value, chatBody, chatIdle, codingBody, codingDone]) {
      expect(step).toContain('Claude');
    }
    const rest = { ...c, ai, footer, copyBar, mocks: {} };
    expect(strings(rest).filter(s => /claude|cursor|chatgpt/i.test(s))).toEqual([]);
  });

  it('leaves out the declined claims', () => {
    const all = strings(c).join(' ');
    expect(all).not.toMatch(/in minutes|hitungan menit|sign-in email|email masuk|never sell|tidak pernah menjual/i);
  });

  it('applies the approved review lines', () => {
    const review = {
      en: {
        sub: 'Add Google and email sign-in to your app, with your logo on every page. Use Othra Cloud or run it on your own servers.',
        proof: 'Runs sign-in for every Altalune app: Yasaku, GOpenWA, OAgent and OpenSheet.',
        cloud: 'Managed by Altalune. We run and update it for you.',
        branding: 'Your logo on every sign-in page.',
        lockIn: 'Am I locked in?',
        security: 'How are tokens kept safe?',
      },
      id: {
        sub: 'Tambahkan masuk dengan Google dan email ke aplikasi Anda, dengan logo Anda di setiap halaman. Pakai Othra Cloud atau jalankan di server Anda sendiri.',
        proof: 'Menjalankan fitur masuk untuk semua aplikasi Altalune: Yasaku, GOpenWA, OAgent, dan OpenSheet.',
        cloud: 'Dikelola oleh Altalune. Kami yang menjalankan dan memperbaruinya.',
        branding: 'Logo Anda di setiap halaman masuk.',
        lockIn: 'Apakah saya terkunci di Othra?',
        security: 'Bagaimana token diamankan?',
      },
    }[locale];
    expect(c.hero.sub).toBe(review.sub);
    expect(c.hero.proof).toBe(review.proof);
    expect(c.openSource.cloud.body).toBe(review.cloud);
    expect(c.openSource.cloud.cta).toBe(c.nav.cta);
    expect(c.branding.title).toBe(review.branding);
    expect(c.faq.items.map(i => i.q)).toEqual(expect.arrayContaining([review.lockIn, review.security]));
  });

  it('marks the named AI apps as their owners\' trademarks', () => {
    expect(c.footer.trademarks).toBe(locale === 'en'
      ? 'Claude is a trademark of its owner.'
      : 'Claude adalah merek dagang milik pemiliknya.');
  });

  it('never names ChatGPT, which is not verified with Othra', () => {
    expect(strings(c).filter(s => /chatgpt/i.test(s))).toEqual([]);
  });

  it('names no other upstream IdP or missing feature', () => {
    const banned = /saml|microsoft|apple|facebook|webhook|dynamic client registration|provider/i;
    expect(strings(c).filter(s => banned.test(s))).toEqual([]);
  });

  it('keeps standards jargon below the standards strip', () => {
    const jargon = /PKCE|RFC|CIMD|OpenID|OIDC|JWKS|JWT|introspection/i;
    expect(aboveStandards.flatMap(key => strings(c[key])).filter(s => jargon.test(s))).toEqual([]);
  });

  it('states no price', () => {
    const price = /Rp|\$|USD|\d\s?(?:k|rb)\b/;
    expect(strings([c.pricing, c.faq]).filter(s => price.test(s))).toEqual([]);
  });
});
