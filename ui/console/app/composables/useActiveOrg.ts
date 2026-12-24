import { useToast } from '#base/components/ui/toast';
import { useErrorMessage } from '#base/composables/useErrorMessage';
import { endSupport } from '~/components/support/useSupport';
import { isPerson } from '~/lib/auth/person';
import { useAuthStore } from '~/stores/auth';
import { useOrgsStore } from '~/stores/orgs';

// A person works in one org at a time; opening another org switches the session to it first, so every call runs in that org; a support session for another org ends before that.
export function useActiveOrg() {
  const auth = useAuthStore();
  const orgs = useOrgsStore();

  async function enter(slug: string): Promise<void> {
    await auth.load();
    if (auth.me?.support && auth.me.support.orgSlug !== slug) {
      try {
        await endSupport();
      } catch (e) {
        useToast().push('error', useErrorMessage()(e, 'error.support_exit').message);
        return;
      }
    }
    await orgs.ensureLoaded();
    const me = auth.me;
    const org = orgs.bySlug(slug);
    if (!me || !org || !isPerson(me) || me.activeOrgSlug === slug) {
      return;
    }
    if (!me.operator) {
      await auth.setActiveOrg(org.id);
      return;
    }
    try {
      await auth.setActiveOrg(org.id);
    } catch {
      // NOTE: an operator may open an org they don't belong to; the switch is refused there and they keep their reach.
    }
  }

  return { enter };
}
