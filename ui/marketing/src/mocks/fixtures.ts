import { en } from '../content/en';

const m = en.mocks;

export const card = m.card;
export const tabs = m.tabs;
export const portal = m.portal;
export const hero = { tabs, card, portal, alt: m.heroAlt };
export const picker = m.picker;
export const resourceServer = m.resourceServer;
export const brand = { ...m.brand, card };
export const portalMock = { ...portal, alt: m.portalAlt };
