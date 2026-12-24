import type { OrgCreateCall } from '~/components/org/create/useOrgCreate';
import { errorCode } from '#base/lib/apperror/message';
import { useLanding } from '~/components/layout/useLanding';
import { useOrgCreate } from '~/components/org/create/useOrgCreate';
import { useOrgsStore } from '~/stores/orgs';

// useOnboarding creates the caller's own first org and lands on its default project; one at their limit who has an org is taken there.
export function useOnboarding() {
  const { resolve } = useLanding();
  const orgs = useOrgsStore();
  const { $authClient: auth } = useNuxtApp();

  const create: OrgCreateCall = async (req) => {
    try {
      return await auth.createOwnOrg(req);
    } catch (e) {
      if (errorCode(e) === 'LIM001') {
        await orgs.load();
        if (orgs.items.length > 0) {
          await navigateTo(await resolve(), { replace: true });
        }
      }
      throw e;
    }
  };

  return useOrgCreate({ create, landing: org => resolve(org.slug) });
}
