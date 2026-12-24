import { createPinia, setActivePinia } from 'pinia';
import { beforeEach, describe, expect, it } from 'vitest';

import { useAuthStore } from '~/stores/auth';
import { useOrgsStore } from '~/stores/orgs';
import { useOrgCreation } from './useOrgCreation';

const acme = { id: 'V3StGXR8Z5jdHj6BmyT2a', slug: 'acme', name: 'Acme' };

describe('useOrgCreation', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
  });

  function given(me: Record<string, unknown>, role?: string) {
    useAuthStore().me = me as never;
    useOrgsStore().items = role ? [{ ...acme, role }] : [];
    return useOrgCreation().canCreate.value;
  }

  it('offers creation where the server allows it, also to someone who owns an org', () => {
    expect(given({ orgCreation: true })).toBe(true);
    expect(given({ orgCreation: true }, 'admin')).toBe(true);
    expect(given({ orgCreation: true }, 'owner')).toBe(true);
  });

  it('never offers it where the server does not, or during a support visit', () => {
    expect(given({ orgCreation: false })).toBe(false);
    expect(given({ orgCreation: true, support: { orgSlug: 'acme' } })).toBe(false);
  });
});
