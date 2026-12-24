import type { ShownError } from '#base/lib/apperror/message';
import type { MyInvite } from '#gen/auth/v1/auth_pb';
import { useErrorMessage } from '#base/composables/useErrorMessage';
import { errorCode } from '#base/lib/apperror/message';
import { useLanding } from '~/components/layout/useLanding';
import { useAuthStore } from '~/stores/auth';
import { useMyInvitesStore } from '~/stores/myInvites';
import { useOrgsStore } from '~/stores/orgs';

// useMyInvites lists the live invites addressed to the signed-in person and joins one, landing on its org.
export function useMyInvites() {
  const { t } = useI18n();
  const { $authClient: auth } = useNuxtApp();
  const showError = useErrorMessage();
  const orgs = useOrgsStore();
  const authStore = useAuthStore();
  const landing = useLanding();

  const invites = useMyInvitesStore();
  const items = computed(() => invites.items);
  const loading = ref(false);
  const error = ref<ShownError | null>(null);
  const accepting = ref('');
  const acceptError = ref<ShownError | null>(null);
  const landingError = ref<ShownError | null>(null);
  let joinedSlug: string | undefined;

  async function load() {
    loading.value = true;
    error.value = null;
    try {
      await invites.load();
    } catch (e) {
      error.value = showError(e, 'error.load_invites');
    } finally {
      loading.value = false;
    }
  }

  // leaveIfEmpty sends away whoever has nothing to do here, and says whether it did.
  async function leaveIfEmpty(): Promise<boolean> {
    if (items.value.length > 0) {
      return false;
    }
    if (orgs.items.length > 0) {
      await navigateTo(await landing.resolve(), { replace: true });
      return true;
    }
    if (error.value || authStore.me?.orgCreation === true) {
      return false;
    }
    await authStore.refresh();
    await navigateTo('/orgs', { replace: true });
    return true;
  }

  // land opens the org an accept joined; it is safe to call again, the accept is done.
  async function land() {
    landingError.value = null;
    try {
      await orgs.load();
      if (orgs.error) {
        return;
      }
      await navigateTo(await landing.resolve(joinedSlug), { replace: true });
    } catch (e) {
      landingError.value = showError(e, 'error.open_joined_org');
    }
  }

  async function accept(id: string) {
    if (accepting.value) {
      return;
    }
    accepting.value = id;
    acceptError.value = null;
    try {
      const res = await auth.acceptMyInvite({ inviteId: id });
      joinedSlug = res.org?.slug;
      invites.items = invites.items.filter(inv => inv.id !== id);
      await land();
    } catch (e) {
      acceptError.value = showError(e, 'error.accept_invite');
      if (errorCode(e) === 'INV001') {
        await load();
        await leaveIfEmpty();
      }
    } finally {
      accepting.value = '';
    }
  }

  function roleLabel(inv: MyInvite): string {
    switch (inv.role) {
      case 'owner':
      case 'admin':
      case 'member':
        return t(`members.role_${inv.role}`);
      case 'custom':
        return inv.roleName || t('members.role_custom');
      default:
        return inv.role;
    }
  }

  return { items, loading, error, accepting, acceptError, landingError, load, leaveIfEmpty, accept, land, roleLabel };
}
