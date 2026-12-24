export interface HeroTab {
  id: 'apps' | 'users';
  label: string;
  consent?: { title: string, willBeAble: string, scopes: string[] };
  pill: string;
  claims: { k: string, v: string }[];
}

export type CardFrame = 'signin' | 'consent' | 'issued' | 'portal';

export interface SignInCopy {
  project: string;
  welcome: string;
  continueTo: string;
  emailLabel: string;
  email: string;
  submit: string;
  or: string;
  google: string;
  newHere: string;
  legal: string;
  signedInAs: string;
  cancel: string;
  allow: string;
  returning: string;
}

export interface PortalCopy {
  nav: string[];
  apps: string[];
  disconnect: string;
  sessions: { device: string, lastSeen: string }[];
  signOut: string;
}

export interface Tenant {
  name: string;
  primary: string;
  onPrimary: string;
}

interface Section {
  eyebrow: string;
  title: string;
  body: string;
}

export interface SiteCopy {
  meta: { title: string, description: string, ogTitle: string, ogDescription: string };
  nav: {
    links: { label: string, href: string }[],
    cta: string,
    themeLabel: string,
    pauseLabel: string,
    playLabel: string,
    languageLabel: string,
    githubLabel: string,
    menuLabel: string,
    skipLabel: string,
    localeLabel: string,
  };
  hero: { eyebrow: string, prefix: string, phrases: string[], sub: string, primaryCta: string, secondaryCta: string, proof: string };
  apps: Section;
  branding: Section;
  portal: Section;
  ai: Section & { ask: string, names: string[], cta: string, trust: string };
  standards: { eyebrow: string, title: string, badges: string[] };
  openSource: Section & {
    license: string,
    github: string,
    cloud: { title: string, body: string, items: string[], cta: string },
    selfHost: { title: string, body: string, items: string[], guide: string, docs: string },
  };
  pricing: { body: string };
  faq: { eyebrow: string, title: string, items: { q: string, a: string }[] };
  finalCta: { title: string, cta: string, github: string };
  copyBar: {
    value: string,
    tabs: [string, string],
    tabsLabel: string,
    chatBody: string,
    codingBody: string,
    copyLink: string,
    copy: string,
    copied: string,
    manual: string,
    chatIdle: string,
    chatDone: string,
    codingDone: string,
  };
  footer: {
    tagline: string,
    columnTitles: { apps: string, legal: string, resources: string },
    terms: string,
    privacy: string,
    github: string,
    copyright: string,
    trademarks: string,
  };
  mocks: {
    heroAlt: string,
    card: SignInCopy,
    tabs: HeroTab[],
    portal: PortalCopy,
    picker: { alt: string, title: string, tiles: [string, string, string], clientId: string },
    resourceServer: { alt: string, name: string, identifier: string, checking: string, verified: string, allowedHosts: string, host: string },
    brand: { alt: string, tenants: Tenant[] },
    portalAlt: string,
    pickerUrl: string,
    serverUrl: string,
    portalUrl: string,
  };
}
