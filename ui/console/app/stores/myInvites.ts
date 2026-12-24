import type { MyInvite } from '#gen/auth/v1/auth_pb';

// useMyInvitesStore holds the live invites addressed to the signed-in person, shared by the org switcher and onboarding.
export const useMyInvitesStore = defineStore('myInvites', () => {
  const { $authClient: client } = useNuxtApp();
  const items = ref<MyInvite[]>([]);
  let loaded = false;
  let inflight: Promise<void> | null = null;

  async function load() {
    try {
      items.value = (await client.listMyInvites({})).invites;
      loaded = true;
    } catch (e) {
      items.value = [];
      loaded = false;
      throw e;
    }
  }

  // ensureLoaded asks once and stays quiet on a failure, so there is nothing to show.
  function ensureLoaded() {
    if (loaded) {
      return Promise.resolve();
    }
    inflight ??= load().catch(() => {}).finally(() => {
      inflight = null;
    });
    return inflight;
  }

  return { items, load, ensureLoaded };
});
