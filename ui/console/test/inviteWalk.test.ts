// @vitest-environment happy-dom
import { create } from '@bufbuild/protobuf';
import { flushPromises, mount } from '@vue/test-utils';
import { createPinia, setActivePinia } from 'pinia';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { WhoamiResponseSchema } from '#gen/auth/v1/auth_pb';
import { mountPage } from '#test/mount-page';
import { fakeStorage, navigateTo, setClient, setRoute } from '#test/nuxt-globals';
import OrgSelector from '~/components/org/OrgSelector.vue';
import Limits from '~/pages/admin/limits.vue';
import Webhooks from '~/pages/o/[org]/projects/[project]/webhooks/index.vue';
import Onboarding from '~/pages/onboarding.vue';
import { useAuthStore } from '~/stores/auth';
import { useOrgsStore } from '~/stores/orgs';
import { useProjectsStore } from '~/stores/projects';

const acme = { id: 'V3StGXR8Z5jdHj6BmyT2a', slug: 'acme', name: 'Acme' };
const beta = { id: 'KdrF3t3FHtppBPmMgj4sy', slug: 'beta', name: 'Beta' };
const gamma = { id: 'Sy6rTn2YkM8wQz3XpN5vG', slug: 'gamma', name: 'Gamma' };
const invite = (id: string, o: typeof acme) => ({ id, orgId: o.id, orgName: o.name, role: 'member', roleName: '', inviterName: 'ivan@example.com' });
const both = [invite('YeDxg2kMYznPJJG3wVmjj', beta), invite('NKtSS5sMeAXrBGtGfaZZX', gamma)];

function setup(orgs: Array<typeof acme>, invites = both) {
  const joined = [...orgs];
  let open = [...invites];
  const me = (activeOrgSlug = 'acme') => create(WhoamiResponseSchema, { source: 'oidc', userId: 'u1', orgCreation: true, activeOrgSlug });
  const auth = {
    whoami: vi.fn(async () => me()),
    listMyInvites: vi.fn(async () => ({ invites: open })),
    acceptMyInvite: vi.fn(async ({ inviteId }: { inviteId: string }) => {
      const to = inviteId === both[0]!.id ? beta : gamma;
      joined.push(to);
      open = open.filter(i => i.id !== inviteId);
      return { org: to };
    }),
    setActiveOrg: vi.fn(async ({ orgId }: { orgId: string }) => ({ me: me(joined.find(o => o.id === orgId)!.slug) })),
  };
  setClient('$authClient', auth);
  setClient('$orgClient', { listOrgs: vi.fn(async () => ({ orgs: [...joined] })) });
  setClient('$projectClient', { listProjects: vi.fn(async ({ orgId }: { orgId: string }) => ({ projects: [{ id: 'x6MH9WPWjktMwCBKHy4pF', orgId, slug: 'default', name: 'Default' }] })) });
  return auth;
}

const entry = (w: ReturnType<typeof mount>) => w.findAll('ul.menu li > button').find(b => b.text().startsWith('org.pending_invites'));

beforeEach(() => {
  setActivePinia(createPinia());
  vi.stubGlobal('localStorage', fakeStorage());
  setRoute({ path: '/o/acme', params: { org: 'acme' } });
});

describe('pending invites in the org switcher', () => {
  it('counts them, asks once and opens onboarding', async () => {
    const auth = setup([acme]);
    useAuthStore().me = { source: 'oidc', userId: 'u1' } as never;
    const w = mount(OrgSelector);
    await flushPromises();
    mount(OrgSelector);
    await flushPromises();
    expect(auth.listMyInvites).toHaveBeenCalledTimes(1);
    expect(entry(w)!.text()).toBe('org.pending_invites|{"count":2}');
    await entry(w)!.trigger('click');
    expect(navigateTo).toHaveBeenCalledWith('/onboarding');
  });

  it.each([['an empty list', async () => ({ invites: [] })], ['a failed list', async () => {
    throw new Error('refused');
  }]])('shows nothing for %s', async (_, list) => {
    setup([acme]).listMyInvites.mockImplementation(list as never);
    const w = mount(OrgSelector);
    await flushPromises();
    expect(entry(w)).toBeUndefined();
  });
});

describe('onboarding for someone who has an org', () => {
  it.each([[0, beta], [1, gamma]])('stays while invites wait, and accepting switches to the new org (invite %i)', async (i, want) => {
    const auth = setup([acme, { ...beta, id: 'B6rTn2YkM8wQz3XpN5vGd', slug: 'other' }]);
    const w = await mountPage(Onboarding);
    expect(navigateTo).not.toHaveBeenCalled();
    expect(w.findAll('li')).toHaveLength(2);
    await w.findAll('li button')[i]!.trigger('click');
    await vi.waitFor(() => expect(navigateTo).toHaveBeenCalledWith(`/o/${want.slug}/projects/default`, { replace: true }));
    expect(auth.setActiveOrg).toHaveBeenLastCalledWith({ orgId: want.id });
  });

  it('leaves when the list fails', async () => {
    setup([acme]).listMyInvites.mockRejectedValue(new Error('down'));
    await mountPage(Onboarding);
    expect(navigateTo).toHaveBeenCalledWith('/o/acme/projects/default', { replace: true });
  });

  it('shows a spinner while the invites load', async () => {
    setup([]).listMyInvites.mockReturnValue(new Promise(() => {}));
    const w = await mountPage(Onboarding);
    expect(w.find('[role="status"] .loading-spinner').exists()).toBe(true);
    expect(w.find('form').exists()).toBe(false);
  });

  it('puts the inviter on a line of its own, and gives the last row no bottom padding', async () => {
    setup([]);
    const w = await mountPage(Onboarding);
    const by = w.findAll('li p').find(p => p.text().startsWith('onboarding.invited_by'))!;
    expect(by.classes()).toContain('truncate');
    expect(by.attributes('title')).toBe(by.text());
    expect(w.get('li').classes()).toContain('last:pb-0');
  });
});

describe('a plan row with no value', () => {
  it('opens empty, so Save cannot pin the default', async () => {
    setClient('$adminClient', {
      listOrgs: vi.fn().mockResolvedValue({ orgs: [] }),
      listUsers: vi.fn().mockResolvedValue({ users: [] }),
      listLimits: vi.fn().mockResolvedValue({ limits: [{ key: 'org.members', subjectKind: 'org', defaultValue: 5n, effective: 5n }], overrides: [], plans: ['first'] }),
    });
    const w = await mountPage(Limits, { attachTo: document.body });
    await w.findAll('tbody button').find(b => b.text() === 'common.edit')!.trigger('click');
    expect((w.get('dialog input[type="number"]').element as HTMLInputElement).value).toBe('');
    w.unmount();
  });
});

describe('webhooks without webhook:read', () => {
  it('says the role cannot view them', async () => {
    useOrgsStore().items = [{ ...acme, role: '', permissions: [], system: false }];
    useProjectsStore().items = [{ id: 'x6MH9WPWjktMwCBKHy4pF', orgId: acme.id, slug: 'web', name: 'Web' }];
    setRoute({ path: '/o/acme/projects/web/webhooks', params: { org: 'acme', project: 'web' } });
    useAuthStore().me = { permissions: ['org:read'] } as never;
    const w = await mountPage(Webhooks, { global: { stubs: { WebhookList: true } } });
    expect(w.text()).toContain('webhooks.no_access');
    expect(w.text()).not.toContain('project.read_only');
    expect(w.findComponent({ name: 'WebhookList' }).exists()).toBe(false);
  });
});
