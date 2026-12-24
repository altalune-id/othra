<script setup lang="ts">
import type { SiteCopy } from '../content';
import { computed, nextTick, shallowRef, useId, useTemplateRef } from 'vue';
import { track } from '../shared/track';
import CopyPromptBar from './CopyPromptBar.vue';

const props = defineProps<{ copy: SiteCopy['copyBar'], url: string }>();

const active = shallowRef(0);
const ids = [useId(), useId()];
const panelId = useId();
const tabRefs = useTemplateRef<HTMLButtonElement[]>('tabRefs');
const panel = useTemplateRef<HTMLElement>('panel');

const mode = computed(() => active.value === 0
  ? { body: props.copy.chatBody, shown: props.url, prompt: props.url, label: props.copy.copyLink, hint: props.copy.chatIdle, done: props.copy.chatDone }
  : { body: props.copy.codingBody, shown: props.copy.value, prompt: props.copy.value, label: props.copy.copy, hint: undefined, done: props.copy.codingDone });

async function select(i: number, focusTab = false) {
  if (i !== active.value && i === 1) {
    track('tab_coding_select');
  }
  active.value = i;
  if (focusTab) {
    await nextTick();
    tabRefs.value?.[i]?.focus();
  }
}

function onKey(event: KeyboardEvent) {
  const keys: Record<string, number> = { ArrowRight: 1, ArrowLeft: -1, Home: -active.value, End: 1 - active.value };
  const step = keys[event.key];
  if (step === undefined) {
    return;
  }
  event.preventDefault();
  select((active.value + step + 2) % 2, true);
}

defineExpose({
  focus: async () => {
    active.value = 0;
    await nextTick();
    const button = panel.value?.querySelector('button');
    button?.scrollIntoView({ block: 'center' });
    button?.focus({ preventScroll: true });
  },
});
</script>

<template>
  <div class="flex flex-col gap-3">
    <div role="tablist" :aria-label="copy.tabsLabel" class="tabs tabs-box w-fit text-ui">
      <button
        v-for="(label, i) in copy.tabs"
        :id="ids[i]"
        ref="tabRefs"
        :key="label"
        type="button"
        role="tab"
        class="tab"
        :class="{ 'tab-active': active === i }"
        :aria-selected="active === i ? 'true' : 'false'"
        :aria-controls="panelId"
        :tabindex="active === i ? 0 : -1"
        @click="select(i)"
        @keydown="onKey"
      >
        {{ label }}
      </button>
    </div>
    <div :id="panelId" ref="panel" role="tabpanel" :aria-labelledby="ids[active]" class="flex flex-col gap-3">
      <p class="text-ui text-base-content/70">
        {{ mode.body }}
      </p>
      <code class="block truncate rounded-field border border-base-300 bg-base-200 px-3 py-2 font-mono text-ui">{{ mode.shown }}</code>
      <CopyPromptBar
        :key="active"
        :prompt="mode.prompt"
        :copy-label="mode.label"
        :copied-label="copy.copied"
        :manual-label="copy.manual"
        :hint="mode.hint"
        :success-hint="mode.done"
        @copied="track(active === 0 ? 'copy_link_click' : 'copy_prompt_click')"
      />
    </div>
  </div>
</template>
