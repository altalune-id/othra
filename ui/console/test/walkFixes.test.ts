// @vitest-environment happy-dom
import { flushPromises, mount } from '@vue/test-utils';
import { createPinia, setActivePinia } from 'pinia';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ref } from 'vue';
import DataTable from '#base/components/ui/DataTable.vue';
import { mountPage } from '#test/mount-page';
import { setClient, setKnownKeys, setRoute } from '#test/nuxt-globals';
import ActivityList from '~/components/activity/ActivityList.vue';
import { useActivityRows } from '~/components/activity/useActivityRows';
import { useLimitEdit } from '~/components/admin/useLimitEdit';
import { useNavCrumbs } from '~/components/layout/useNavCrumbs';
import { useOrgNav } from '~/components/layout/useOrgNav';
import { useProjectNav } from '~/components/project/useProjectNav';
import Users from '~/pages/admin/users.vue';
import { useAuthStore } from '~/stores/auth';

const event = { id: 'e1', actorKind: 'staff', actorId: 'a', actorEmail: 'ann@example.com', action: 'limit.cleared', targetKind: 'user', targetId: 'Ub4tR7wQ2xKp9VbNc3HzL', reason: '', detail: { key: 'user.orgs_created' } };

beforeEach(() => {
  setActivePinia(createPinia());
  setRoute({ path: '/o/acme', params: { org: 'acme', project: 'shop' } });
});

describe('admin walk fixes', () => {
  it('names a limit by its label and a person by their email', () => {
    setKnownKeys('limits.key_user_orgs_created');
    const rows = useActivityRows(ref([event]), { [event.targetId]: 'bo@example.com' });
    expect(rows.value[0]!.target).toBe('bo@example.com · limits.key_user_orgs_created');
  });

  it('breaks an activity target at spaces only and keeps the actor on one line', () => {
    const labels = { caption: 'c', when: 'w', actor: 'a', action: 'ac', target: 't', reason: 'r', empty: 'e', emptyBody: 'b', loadMore: 'm' };
    const w = mount(ActivityList, { props: { labels, rows: [{ id: '1', when: 'now', actor: 'ann@example.com', action: 'x', target: 'bo@example.com', reason: '' }] } });
    expect(w.html()).not.toContain('break-all');
    expect(w.findAll('tbody span').find(s => s.text() === 'ann@example.com')!.classes()).toContain('whitespace-nowrap');
  });

  it('lets the users table scroll instead of squeezing its columns', async () => {
    setClient('$adminClient', { listUsers: vi.fn().mockResolvedValue({ users: [] }) });
    const w = await mountPage(Users);
    await flushPromises();
    expect(w.findComponent(DataTable).props('fixed')).toBe(false);
  });

  it('hides the API key and webhook links from a role that cannot read them', () => {
    useAuthStore().me = { permissions: ['org:read', 'project:read'] } as never;
    expect(useOrgNav().value.items.map(i => i.key)).not.toContain('api-keys');
    expect(useProjectNav().value.flatMap(g => g.items).map(i => i.key)).not.toContain('webhooks');
    useAuthStore().me = { permissions: ['apikey:read', 'webhook:read'] } as never;
    expect(useOrgNav().value.items.map(i => i.key)).toContain('api-keys');
    expect(useProjectNav().value.flatMap(g => g.items).map(i => i.key)).toContain('webhooks');
  });

  it('names the platform section in the top bar', () => {
    setRoute({ path: '/admin/users', params: {} });
    expect(useNavCrumbs().place.value).toEqual({ label: 'admin.platform' });
  });

  it('starts an override with no value, and will not save it until one is given', () => {
    setClient('$adminClient', {});
    const edit = useLimitEdit(ref('first'));
    edit.show();
    expect(edit.value.value).toBe('');
    edit.subject.value = 'x';
    edit.key.value = 'org.projects';
    expect(edit.ready.value).toBe(false);
    edit.value.value = 0;
    expect(edit.ready.value).toBe(true);
    edit.value.value = '';
    edit.unlimited.value = true;
    expect(edit.ready.value).toBe(true);
  });

  it('locks the target while editing, and clears a plan value', async () => {
    const clearLimit = vi.fn().mockResolvedValue({});
    setClient('$adminClient', { clearLimit, listLimits: vi.fn().mockResolvedValue({ limits: [], overrides: [], plans: [] }) });
    const edit = useLimitEdit(ref('first'));
    edit.show();
    expect(edit.locked.value).toBe(false);
    edit.show({ kind: 'org', subject: 'o1', key: 'org.projects', value: 3 });
    expect(edit.locked.value).toBe(true);
    await edit.clear({ subjectKind: 'plan', subjectId: 'first', key: 'org.projects' });
    expect(clearLimit).toHaveBeenCalledWith({ target: { target: { case: 'plan', value: 'first' } }, key: 'org.projects' });
  });
});
