import { useAuthStore } from '~/stores/auth';

// useOrgCreation says whether "New organization" is offered: where the server allows it, never during a support visit; the form shows a reached limit.
export function useOrgCreation() {
  const auth = useAuthStore();
  const canCreate = computed(() => auth.me?.orgCreation === true && !auth.me.support);
  return { canCreate };
}
