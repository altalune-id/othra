<script setup lang="ts">
import type { CardFrame, HeroTab, PortalCopy, SignInCopy } from '../content/types';
import type { Cue } from '../shared/composables/useTimeline';
import { computed, nextTick, reactive, useTemplateRef } from 'vue';
import { useInView } from '../shared/composables/useInView';
import { useReducedMotion } from '../shared/composables/useReducedMotion';
import { useTimeline } from '../shared/composables/useTimeline';
import HeroTabs from './HeroTabs.vue';
import SignInCard from './SignInCard.vue';
import TokenClaims from './TokenClaims.vue';
import TokenPill from './TokenPill.vue';

type Pressable = 'google' | 'allow' | 'disconnect';

const props = defineProps<{
  copy: {
    tabs: HeroTab[],
    card: SignInCopy,
    portal: PortalCopy,
    alt: string,
  },
  frame?: CardFrame | 'final',
  tab?: number,
}>();

interface State {
  tab: number;
  frame: CardFrame;
  leaving: boolean;
  live: boolean;
  pressing: Pressable | null;
  removing: boolean;
  pill: boolean;
  claims: boolean;
  cursor: Pressable | null;
  cursorAt: { x: number, y: number };
  resize: { from: number, to: number } | null;
}

function frameState(frame: CardFrame | 'final', tab?: number): State {
  return {
    tab: tab ?? (frame === 'portal' ? props.copy.tabs.findIndex(t => t.id === 'users') : 0),
    frame: frame === 'final' ? 'issued' : frame,
    leaving: false,
    live: false,
    pressing: null,
    removing: false,
    pill: frame === 'final',
    claims: frame === 'final',
    cursor: null,
    cursorAt: { x: 0, y: 0 },
    resize: null,
  };
}

const pinned = computed(() => props.frame !== undefined || props.tab !== undefined);
const state = reactive(frameState(props.frame ?? 'final', props.tab));

const root = useTemplateRef<HTMLElement>('root');
const card = useTemplateRef<{ $el: HTMLElement }>('card');
const inView = useInView(root);
const reduced = useReducedMotion();

function apply(next: Partial<State>) {
  Object.assign(state, next);
}

function pointAt(target: Pressable) {
  const box = root.value?.getBoundingClientRect();
  const el = root.value?.querySelector(`[data-${target}]`)?.getBoundingClientRect();
  if (box && el) {
    state.cursorAt = { x: el.left - box.left + el.width / 2, y: el.top - box.top + el.height / 2 };
  }
  state.cursor = target;
}

function swap(frame: CardFrame) {
  const from = card.value?.$el.offsetHeight ?? 0;
  apply({ frame, leaving: false, live: true, pressing: null, resize: null });
  nextTick(() => {
    state.resize = { from, to: card.value?.$el.offsetHeight ?? 0 };
  });
}

function signInSlot(tab: number, at: number): Cue[] {
  return [
    { at, run: () => apply({ ...frameState('signin', tab), live: true }) },
    { at: at + 800, run: () => pointAt('google') },
    { at: at + 1400, run: () => apply({ pressing: 'google' }) },
    { at: at + 1700, run: () => apply({ leaving: true }) },
    { at: at + 1900, run: () => swap('consent') },
    { at: at + 4200, run: () => pointAt('allow') },
    { at: at + 4800, run: () => apply({ pressing: 'allow' }) },
    { at: at + 5100, run: () => apply({ leaving: true, cursor: null }) },
    { at: at + 5300, run: () => swap('issued') },
    { at: at + 5700, run: () => apply({ pill: true, claims: true }) },
    { at: at + 8400, run: () => apply({ leaving: true, pill: false, claims: false }) },
  ];
}

function usersSlot(tab: number, at: number): Cue[] {
  return [
    { at, run: () => apply({ ...frameState('portal', tab), live: true }) },
    { at: at + 800, run: () => pointAt('disconnect') },
    { at: at + 1400, run: () => apply({ pressing: 'disconnect' }) },
    { at: at + 1700, run: () => apply({ removing: true, cursor: null }) },
    { at: at + 2400, run: () => apply({ pill: true }) },
    { at: at + 8400, run: () => apply({ leaving: true, removing: false, pressing: null, pill: false }) },
  ];
}

const { running } = useTimeline({
  intro: [{ at: 0, run: () => apply({ ...frameState('signin', 0), live: true }) }],
  introMs: 600,
  loop: props.copy.tabs.flatMap((t, i) => (t.id === 'users' ? usersSlot(i, i * 9000) : signInSlot(i, i * 9000))),
  loopMs: props.copy.tabs.length * 9000,
  inView: computed(() => inView.value && !pinned.value),
  reduced,
  onReset: () => {
    if (!pinned.value) {
      apply(frameState('final'));
    }
  },
});

const tab = computed(() => props.copy.tabs[state.tab]!);
const claims = computed(() => tab.value.claims.length > 0 ? tab.value.claims : props.copy.tabs[0]!.claims);
const cardStyle = computed(() => state.resize ? { '--from-h': `${state.resize.from}px`, '--to-h': `${state.resize.to}px` } : undefined);
</script>

<template>
  <div
    ref="root"
    role="img"
    :aria-label="copy.alt"
    class="stage relative isolate h-176 overflow-hidden lg:h-166"
    :class="{ 'is-running': running }"
  >
    <div aria-hidden="true" class="relative flex h-full flex-col items-center justify-center gap-4 px-4">
      <SignInCard
        ref="card"
        :class="{ 'is-resizing': state.resize }"
        :style="cardStyle"
        :frame="state.frame"
        :tab="tab"
        :copy="copy.card"
        :portal="copy.portal"
        :pressing="state.pressing"
        :live="state.live"
        :leaving="state.leaving"
        :removing="state.removing"
      />
      <TokenPill :text="tab.pill" :shown="state.pill" />
      <HeroTabs class="mt-2" :tabs="copy.tabs.map(t => t.label)" :active="state.tab" />
    </div>
    <TokenClaims
      aria-hidden="true"
      class="absolute top-35 left-12 hidden opacity-85 xl:block"
      :claims="claims"
      :shown="state.claims"
    />
    <svg
      v-if="state.cursor"
      aria-hidden="true"
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      class="motion-cursor pointer-events-none absolute top-0 left-0 size-6 drop-shadow transition-transform duration-500 ease-out"
      :style="{ transform: `translate(${state.cursorAt.x}px, ${state.cursorAt.y}px)` }"
    >
      <path d="M4 3l7 17 2.5-7.5L21 10z" fill="var(--color-base-content)" stroke="var(--color-base-100)" stroke-width="1.5" stroke-linejoin="round" />
    </svg>
  </div>
</template>
