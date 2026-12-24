<script setup lang="ts">
import type { PortalCopy } from '../content/types';
import { computed, shallowRef, useTemplateRef } from 'vue';
import { useInView } from '../shared/composables/useInView';
import { useReducedMotion } from '../shared/composables/useReducedMotion';
import { useTimeline } from '../shared/composables/useTimeline';

const props = withDefaults(defineProps<{
  copy: PortalCopy & { alt: string },
  removing?: boolean,
}>(), { removing: undefined });

const removing = shallowRef(props.removing ?? false);
const root = useTemplateRef<HTMLElement>('root');
const inView = useInView(root);

useTimeline({
  loop: [
    { at: 1200, run: () => (removing.value = true) },
    { at: 5600, run: () => (removing.value = false) },
  ],
  loopMs: 6000,
  inView: computed(() => inView.value && props.removing === undefined),
  reduced: useReducedMotion(),
  onReset: () => {
    if (props.removing === undefined) {
      removing.value = false;
    }
  },
});
</script>

<template>
  <div ref="root" role="img" :aria-label="copy.alt" class="w-full bg-base-100">
    <div aria-hidden="true" class="grid gap-4 bg-base-100 p-4 text-ui sm:grid-cols-[10rem_1fr] sm:p-6">
      <ul class="menu menu-sm hidden w-full p-0 sm:flex">
        <li v-for="(item, i) in copy.nav" :key="item">
          <span :class="{ 'menu-active': i === 2 }">{{ item }}</span>
        </li>
      </ul>
      <div class="flex min-w-0 flex-col gap-3">
        <p class="text-base font-semibold">
          {{ copy.nav[2] }}
        </p>
        <ul class="flex flex-col gap-2">
          <li
            v-for="(session, i) in copy.sessions"
            :key="session.device"
            class="portal-row flex items-center justify-between gap-3 rounded-box border border-base-300 p-3"
            :class="{ 'is-removing': removing && i === 1 }"
          >
            <span class="flex min-w-0 flex-col">
              <span class="truncate font-medium">{{ session.device }}</span>
              <span class="truncate text-base-content/70">{{ session.lastSeen }}</span>
            </span>
            <span v-if="i > 0" class="btn btn-ghost btn-sm shrink-0">{{ copy.signOut }}</span>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>
