<script setup lang="ts">
import { nextTick, onBeforeUnmount, shallowRef, useId, useTemplateRef } from 'vue';

const props = defineProps<{
  prompt: string,
  copyLabel: string,
  copiedLabel: string,
  manualLabel: string,
  hint?: string,
  successHint?: string,
}>();

const emit = defineEmits<{ copied: [] }>();

const promptId = useId();
const hintId = useId();
const manualBox = useTemplateRef<HTMLTextAreaElement>('manualBox');

const copied = shallowRef(false);
const done = shallowRef(false);
const manual = shallowRef(false);
const announcement = shallowRef('');
let timer: ReturnType<typeof setTimeout> | undefined;

async function clipboardCopy(): Promise<boolean> {
  try {
    if (!navigator.clipboard?.writeText) {
      return false;
    }
    await navigator.clipboard.writeText(props.prompt);
    return true;
  } catch {
    return false;
  }
}

function legacyCopy(): boolean {
  const area = document.createElement('textarea');
  area.value = props.prompt;
  area.setAttribute('readonly', '');
  area.style.position = 'fixed';
  area.style.top = '0';
  area.style.left = '0';
  area.style.opacity = '0';
  document.body.append(area);
  area.focus();
  area.select();
  try {
    return document.execCommand('copy');
  } catch {
    return false;
  } finally {
    area.remove();
  }
}

async function copy() {
  const ok = (await clipboardCopy()) || legacyCopy();
  if (!ok) {
    manual.value = true;
    announcement.value = props.manualLabel;
    await nextTick();
    manualBox.value?.focus();
    manualBox.value?.select();
    return;
  }
  manual.value = false;
  done.value = true;
  copied.value = true;
  announcement.value = props.copiedLabel;
  emit('copied');
  clearTimeout(timer);
  timer = setTimeout(() => {
    copied.value = false;
    announcement.value = '';
  }, 2000);
}

onBeforeUnmount(() => clearTimeout(timer));
</script>

<template>
  <div class="w-full">
    <button
      type="button"
      class="btn btn-ghost hairline gap-2 focus-visible:outline-base-content"
      :title="prompt"
      :aria-describedby="hint || successHint ? `${promptId} ${hintId}` : promptId"
      @click="copy"
    >
      <svg v-if="copied" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="size-4" aria-hidden="true"><path d="M20 6 9 17l-5-5" /></svg>
      <svg v-else xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="size-4" aria-hidden="true"><rect x="8" y="8" width="14" height="14" rx="2" /><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2" /></svg>
      {{ copied ? copiedLabel : copyLabel }}
    </button>
    <span :id="promptId" class="sr-only">{{ prompt }}</span>
    <div v-if="manual" data-manual class="mt-3 flex flex-col gap-1">
      <textarea
        ref="manualBox"
        readonly
        rows="3"
        class="textarea w-full font-mono text-ui"
        :value="prompt"
      />
      <p class="text-ui text-base-content/70">
        {{ manualLabel }}
      </p>
    </div>
    <p v-if="hint || (done && successHint)" :id="hintId" data-hint class="mt-2 text-ui text-base-content/70">
      {{ done && successHint ? successHint : hint }}
    </p>
    <span aria-live="polite" class="sr-only">{{ announcement }}</span>
  </div>
</template>
