// @vitest-environment happy-dom
import { create } from '@bufbuild/protobuf';
import { createPinia, setActivePinia } from 'pinia';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { WhoamiResponseSchema } from '#gen/auth/v1/auth_pb';
import { mountPage } from '#test/mount-page';
import { connectError, fakeStorage, navigateTo, setClient, setKnownKeys } from '#test/nuxt-globals';
import Onboarding from '~/pages/onboarding.vue';
import Orgs from '~/pages/orgs.vue';
import { useAuthStore } from '~/stores/auth';

const org = { id: 'V3StGXR8Z5jdHj6BmyT2a', slug: 'acme', name: 'Acme' };
const project = { id: 'x6MH9WPWjktMwCBKHy4pF', orgId: org.id, slug: 'default', name: 'Default' };

function setup(orgs: Array<typeof org & { role?: string }>, orgCreation: boolean) {
  setClient('$authClient', { whoami: vi.fn().mockResolvedValue(create(WhoamiResponseSchema, { orgCreation })), listMyInvites: vi.fn().mockResolvedValue({ invites: [] }), setActiveOrg: vi.fn().mockResolvedValue({}), createOwnOrg: vi.fn().mockResolvedValue({ org }) });
  setClient('$orgClient', { listOrgs: vi.fn().mockResolvedValue({ orgs }) });
  setClient('$projectClient', { listProjects: vi.fn().mockResolvedValue({ projects: [project] }) });
}

beforeEach(() => {
  setActivePinia(createPinia());
  vi.stubGlobal('localStorage', fakeStorage());
});

describe('onboarding page', () => {
  it('asks a new cloud user for their first org and creates it', async () => {
    setup([], true);
    const w = await mountPage(Onboarding);
    expect(navigateTo).not.toHaveBeenCalled();
    expect(w.find('h1').text()).toBe('onboarding.title');
    await w.find('input[type="text"]').setValue('Acme');
    await w.find('form').trigger('submit');
    await vi.waitFor(() => expect(navigateTo).toHaveBeenCalledWith('/o/acme/projects/default'));
  });

  it('sends someone who already has an org to it', async () => {
    setup([org], true);
    await mountPage(Onboarding);
    expect(navigateTo).toHaveBeenCalledWith('/o/acme/projects/default', { replace: true });
  });

  it('sends someone who may not create orgs to the org list', async () => {
    setup([], false);
    await mountPage(Onboarding);
    expect(navigateTo).toHaveBeenCalledWith('/orgs', { replace: true });
  });
});

const beta = { id: 'KdrF3t3FHtppBPmMgj4sy', slug: 'beta', name: 'Beta' };
const invites = [
  { id: 'YeDxg2kMYznPJJG3wVmjj', orgId: org.id, orgName: 'Acme', role: 'member', roleName: '', inviterName: 'Ivan' },
  { id: 'NKtSS5sMeAXrBGtGfaZZX', orgId: beta.id, orgName: 'Beta', role: 'custom', roleName: 'Support', inviterName: '' },
];

function setupInvited(orgCreation: boolean) {
  const joined: Array<typeof org> = [];
  const me = (activeOrgSlug = '') => create(WhoamiResponseSchema, { source: 'oidc', userId: 'u1', orgCreation, pendingInviteCount: invites.length - joined.length, activeOrgSlug });
  const auth = {
    whoami: vi.fn(async () => me()),
    listMyInvites: vi.fn().mockResolvedValue({ invites }),
    acceptMyInvite: vi.fn(async ({ inviteId }: { inviteId: string }) => {
      const to = inviteId === invites[0]!.id ? org : beta;
      joined.push(to);
      return { org: to };
    }),
    setActiveOrg: vi.fn(async ({ orgId }: { orgId: string }) => ({ me: me(orgId === org.id ? org.slug : beta.slug) })),
    createOwnOrg: vi.fn(),
  };
  const listOrgs = vi.fn(async () => ({ orgs: [...joined] }));
  setClient('$authClient', auth);
  setClient('$orgClient', { listOrgs });
  setClient('$projectClient', { listProjects: vi.fn(async ({ orgId }: { orgId: string }) => ({ projects: [{ ...project, orgId }] })) });
  return { auth, joined, listOrgs };
}

describe('onboarding with invites', () => {
  it('shows the invites first and the create form below them', async () => {
    setupInvited(true);
    const w = await mountPage(Onboarding);
    expect(navigateTo).not.toHaveBeenCalled();
    expect(w.findAll('h1').map(h => h.text())).toEqual(['onboarding.invites_title']);
    expect(w.findAll('li').length).toBe(2);
    expect(w.text()).toContain('Support');
    expect(w.get('form h2').text()).toBe('onboarding.create_instead');
    expect(w.html().indexOf('<section')).toBeLessThan(w.html().indexOf('<form'));
  });

  it('hides the create form when the person may not create an organization', async () => {
    setupInvited(false);
    const w = await mountPage(Onboarding);
    expect(navigateTo).not.toHaveBeenCalled();
    expect(w.findAll('li').length).toBe(2);
    expect(w.find('form').exists()).toBe(false);
  });

  it.each([[0, org], [1, beta]])('makes the joined org active, not the other one (invite %i)', async (i, want) => {
    const { auth, joined } = setupInvited(true);
    const other = i === 0 ? beta : org;
    localStorage.setItem('othra_recent', JSON.stringify({ orgs: [other.slug], projects: {} }));
    const w = await mountPage(Onboarding);
    joined.push(other);
    await w.findAll('li button')[i]!.trigger('click');
    await vi.waitFor(() => expect(navigateTo).toHaveBeenCalledWith(`/o/${want.slug}/projects/default`, { replace: true }));
    expect(auth.acceptMyInvite).toHaveBeenCalledWith({ inviteId: invites[i]!.id });
    expect(auth.setActiveOrg.mock.calls).toEqual([[{ orgId: want.id }]]);
    expect(useAuthStore().me?.activeOrgSlug).toBe(want.slug);
    expect(auth.createOwnOrg).not.toHaveBeenCalled();
  });

  it('keeps the page and shows why a limit refused the invite', async () => {
    setKnownKeys('apperror.LIM001');
    const { auth } = setupInvited(false);
    auth.acceptMyInvite.mockRejectedValue(connectError('LIM001'));
    const w = await mountPage(Onboarding);
    await w.findAll('li button')[0]!.trigger('click');
    await vi.waitFor(() => expect(w.text()).toContain('apperror.LIM001'));
    expect(w.findAll('li').length).toBe(2);
    expect(navigateTo).not.toHaveBeenCalled();
  });

  it('offers to open the joined org again, not to accept again, when only the landing failed', async () => {
    const { auth } = setupInvited(true);
    auth.setActiveOrg.mockRejectedValueOnce(new Error('down'));
    const w = await mountPage(Onboarding);
    await w.findAll('li button')[0]!.trigger('click');
    await vi.waitFor(() => expect(w.text()).toContain('error.open_joined_org'));
    expect(w.text()).not.toContain('error.accept_invite');
    expect(w.findAll('li').length).toBe(0);
    expect(w.find('form').exists()).toBe(false);
    await w.findAll('button').find(b => b.text() === 'common.retry')!.trigger('click');
    await vi.waitFor(() => expect(navigateTo).toHaveBeenCalledWith(`/o/${org.slug}/projects/default`, { replace: true }));
    expect(auth.acceptMyInvite).toHaveBeenCalledTimes(1);
  });

  it('leaves for the org list, with fresh counts, when the last invite is gone', async () => {
    setKnownKeys('apperror.INV001');
    const { auth } = setupInvited(false);
    const w = await mountPage(Onboarding);
    auth.acceptMyInvite.mockRejectedValue(connectError('INV001'));
    auth.listMyInvites.mockResolvedValue({ invites: [] });
    auth.whoami.mockResolvedValue(create(WhoamiResponseSchema, { orgCreation: false }));
    await w.findAll('li button')[0]!.trigger('click');
    await vi.waitFor(() => expect(navigateTo).toHaveBeenCalledWith('/orgs', { replace: true }));
    expect(useAuthStore().me?.pendingInviteCount).toBe(0);
  });

  it('retries the invites after a load error', async () => {
    const { auth } = setupInvited(false);
    auth.listMyInvites.mockRejectedValueOnce(new Error('down'));
    const w = await mountPage(Onboarding);
    expect(navigateTo).not.toHaveBeenCalled();
    await w.findAll('button').find(b => b.text() === 'common.retry')!.trigger('click');
    await vi.waitFor(() => expect(w.findAll('li').length).toBe(2));
  });

  it('retries the orgs after a load error, then shows the invites', async () => {
    const { listOrgs } = setupInvited(true);
    listOrgs.mockRejectedValueOnce(new Error('down'));
    const w = await mountPage(Onboarding);
    expect(w.find('section').exists()).toBe(false);
    await w.findAll('button').find(b => b.text() === 'common.retry')!.trigger('click');
    await vi.waitFor(() => expect(w.findAll('li').length).toBe(2));
  });

  it('does not land when the orgs fail to reload after joining', async () => {
    const { listOrgs } = setupInvited(true);
    const w = await mountPage(Onboarding);
    listOrgs.mockRejectedValueOnce(new Error('down'));
    await w.findAll('li button')[0]!.trigger('click');
    await vi.waitFor(() => expect(w.text()).toContain('common.retry'));
    expect(navigateTo).not.toHaveBeenCalled();
  });
});

describe('org list with no orgs', () => {
  it('sends an invited person who may not create one to onboarding', async () => {
    setupInvited(false);
    await mountPage(Orgs);
    expect(navigateTo).toHaveBeenCalledWith('/onboarding', { replace: true });
  });

  it('sends a caller who may create one to onboarding, the one first-org path', async () => {
    setup([], true);
    await mountPage(Orgs);
    expect(navigateTo).toHaveBeenCalledWith('/onboarding', { replace: true });
  });

  it.each(['admin', 'owner'])('offers New organization to a cloud %s', async (role) => {
    setup([{ ...org, role }], true);
    const w = await mountPage(Orgs);
    expect(w.text()).toContain('org.new');
  });

  it('shows the empty state to a caller who may not', async () => {
    setup([], false);
    const w = await mountPage(Orgs);
    expect(navigateTo).not.toHaveBeenCalled();
    expect(w.text()).toContain('org.none_title');
  });
});
