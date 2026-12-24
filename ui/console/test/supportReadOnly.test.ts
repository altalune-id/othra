// @vitest-environment happy-dom
import { flushPromises } from '@vue/test-utils';
import { createPinia, setActivePinia } from 'pinia';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { mountPage } from '#test/mount-page';
import { setClient, setRoute } from '#test/nuxt-globals';
import { useOrgCreation } from '~/components/org/create/useOrgCreation';
import WebhookList from '~/components/webhook/list/WebhookList.vue';
import AccountShell from '~/pages/account.vue';
import Deliveries from '~/pages/o/[org]/projects/[project]/webhooks/[webhook].vue';
import Webhooks from '~/pages/o/[org]/projects/[project]/webhooks/index.vue';
import { useAuthStore } from '~/stores/auth';
import { useOrgsStore } from '~/stores/orgs';
import { useProjectsStore } from '~/stores/projects';

const orgId = 'B6rTn1YkM8wQz3XpL5vGd';
const projectId = 'x6MH9WPWjktMwCBKHy4pF';
const hook = { id: 'H3nVb8XqT1wLp6RkZ2mJc', projectId, url: 'https://example.com/hook', description: '', eventTypes: [], active: true };

function signIn(extra: Record<string, unknown>) {
  const me = { source: 'oidc', userId: 'u1', orgCreation: true, permissions: ['webhook:read'], ...extra };
  setClient('$authClient', { whoami: vi.fn().mockResolvedValue(me) });
  useAuthStore().me = me as never;
}

const visit = () => signIn({ staff: true, support: { orgSlug: 'acme' } });
const writer = () => signIn({ permissions: ['webhook:*'] });

beforeEach(() => {
  setActivePinia(createPinia());
  vi.stubGlobal('definePageMeta', vi.fn());
  useOrgsStore().items = [{ id: orgId, slug: 'acme', name: 'Acme', role: '', permissions: [] }];
  useOrgsStore().loaded = true;
  useProjectsStore().items = [{ id: projectId, orgId, slug: 'web', name: 'Web' }];
  setRoute({ path: '/o/acme/projects/web/webhooks', params: { org: 'acme', project: 'web', webhook: hook.id } });
  setClient('$webhookClient', {
    listWebhooks: vi.fn().mockResolvedValue({ webhooks: [hook] }),
    listWebhookDeliveries: vi.fn().mockResolvedValue({ deliveries: [] }),
  });
});

describe('a read-only support visit', () => {
  it('offers no webhook changes in the list, only the logs', async () => {
    visit();
    const w = await mountPage(WebhookList, { pageProps: { orgId, projectId } });
    await flushPromises();
    expect(w.text()).toContain('webhooks.logs');
    for (const action of ['webhooks.ping', 'webhooks.deactivate', 'webhooks.rotate', 'common.delete']) {
      expect(w.find('tbody').text()).not.toContain(action);
    }
  });

  it('keeps them for someone who may write', async () => {
    writer();
    const w = await mountPage(WebhookList, { pageProps: { orgId, projectId } });
    await flushPromises();
    expect(w.find('tbody').text()).toContain('webhooks.rotate');
  });

  it('offers no new webhook and no delivery retry', async () => {
    visit();
    const list = await mountPage(Webhooks, { global: { stubs: { WebhookList: true } } });
    expect(list.text()).not.toContain('webhooks.new');
    const deliveries = await mountPage(Deliveries);
    await flushPromises();
    expect(deliveries.text()).toContain('common.refresh');
    expect(deliveries.text()).not.toContain('webhooks.retry_failed');
  });

  it('turns every control on the account pages off', async () => {
    visit();
    const w = await mountPage(AccountShell, { global: { stubs: { NuxtPage: true, AccountSidebar: true, ConsoleTopBar: true } } });
    expect(w.get('fieldset').attributes('disabled')).toBeDefined();
    expect(w.text()).toContain('support.changes_off');
  });

  it('leaves the account pages on outside a visit', async () => {
    writer();
    const w = await mountPage(AccountShell, { global: { stubs: { NuxtPage: true, AccountSidebar: true, ConsoleTopBar: true } } });
    expect(w.get('fieldset').attributes('disabled')).toBeUndefined();
    expect(w.text()).not.toContain('support.changes_off');
  });

  it('offers no new organization', () => {
    visit();
    expect(useOrgCreation().canCreate.value).toBe(false);
    writer();
    expect(useOrgCreation().canCreate.value).toBe(true);
  });
});
