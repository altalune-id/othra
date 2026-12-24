<script setup lang="ts">
import type { SignInCopy } from '../content/types';
import { computed, shallowRef, useTemplateRef } from 'vue';
import { useInView } from '../shared/composables/useInView';
import { useReducedMotion } from '../shared/composables/useReducedMotion';
import { useTimeline } from '../shared/composables/useTimeline';
import BrandSwatch from './BrandSwatch.vue';
import SignInCard from './SignInCard.vue';

const props = defineProps<{
  copy: { alt: string, tenants: { name: string, primary: string, onPrimary: string }[], card: SignInCopy },
  active?: number,
}>();

const current = shallowRef(props.active ?? 0);
const root = useTemplateRef<HTMLElement>('root');
const inView = useInView(root);

useTimeline({
  loop: props.copy.tenants.map((_, i) => ({ at: i * 3500, run: () => (current.value = i) })),
  loopMs: props.copy.tenants.length * 3500,
  inView: computed(() => inView.value && props.active === undefined),
  reduced: useReducedMotion(),
  onReset: () => {
    if (props.active === undefined) {
      current.value = 0;
    }
  },
});

const tenant = computed(() => props.copy.tenants[current.value]!);
</script>

<template>
  <div ref="root" role="img" :aria-label="copy.alt" data-theme="site-light" class="brand-swap flex w-full flex-col items-center gap-4 bg-transparent text-base-content">
    <div aria-hidden="true" class="w-full max-w-md overflow-hidden rounded-box border border-base-300 bg-base-200 shadow-card">
      <div class="grid place-items-center p-4 sm:p-6">
        <SignInCard frame="signin" :copy="copy.card" :brand="tenant" class="shadow-card" />
      </div>
    </div>
    <div aria-hidden="true" class="flex flex-wrap justify-center gap-2">
      <BrandSwatch v-for="(t, i) in copy.tenants" :key="t.name" :name="t.name" :hex="t.primary" :active="i === current" />
    </div>
  </div>
</template>
