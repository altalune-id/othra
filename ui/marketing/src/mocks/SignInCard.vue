<script setup lang="ts">
import type { CardFrame, HeroTab, PortalCopy, SignInCopy } from '../content/types';
import { computed } from 'vue';

const props = defineProps<{
  frame: CardFrame,
  tab?: HeroTab,
  copy: SignInCopy,
  portal?: PortalCopy,
  pressing?: 'google' | 'allow' | 'disconnect' | null,
  brand?: { name: string, primary: string, onPrimary: string },
  live?: boolean,
  leaving?: boolean,
  removing?: boolean,
}>();

const style = computed(() => props.brand
  ? { '--color-primary': props.brand.primary, '--color-primary-content': props.brand.onPrimary }
  : undefined);
const initial = computed(() => (props.brand?.name ?? props.copy.project).charAt(0));
const shown = computed(() => props.live && !props.leaving);
</script>

<template>
  <div class="signin-card w-full max-w-100 rounded-box border border-base-300 bg-base-100 p-6 text-sm text-base-content shadow-pop sm:p-8" :style="style">
    <div class="card-frame flex flex-col gap-5" :class="{ 'is-shown': !leaving, 'is-leaving': leaving }" :data-frame="frame">
      <template v-if="frame === 'signin'">
        <div class="flex flex-col gap-3">
          <span class="brand-tile grid size-10 place-items-center rounded-field bg-primary text-lg font-semibold text-primary-content">{{ initial }}</span>
          <p class="text-2xl font-semibold text-balance">
            {{ copy.welcome }}
          </p>
        </div>
        <p class="-mt-2 text-base-content/70">
          {{ copy.continueTo }}
        </p>
        <div class="flex flex-col gap-3">
          <div class="fieldset gap-1 p-0">
            <span class="label text-ui text-base-content">{{ copy.emailLabel }}</span>
            <span class="input w-full">{{ copy.email }}</span>
          </div>
          <span class="btn btn-primary w-full">{{ copy.submit }}</span>
        </div>
        <div class="divider my-0 text-xs">
          {{ copy.or }}
        </div>
        <span
          data-google
          class="btn w-full gap-2.5 font-['Google_Sans_Flex',Roboto,Arial,sans-serif] text-sm/5 font-medium [--btn-color:#f2f2f2] [--btn-fg:#1f1f1f]"
          :class="{ 'is-pressing': pressing === 'google' }"
        >
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48" class="size-5 shrink-0">
            <path fill="#EA4335" d="M24 9.5c3.54 0 6.71 1.22 9.21 3.6l6.85-6.85C35.9 2.38 30.47 0 24 0 14.62 0 6.51 5.38 2.56 13.22l7.98 6.19C12.43 13.72 17.74 9.5 24 9.5z" />
            <path fill="#4285F4" d="M46.98 24.55c0-1.57-.15-3.09-.38-4.55H24v9.02h12.94c-.58 2.96-2.26 5.48-4.78 7.18l7.73 6c4.51-4.18 7.09-10.36 7.09-17.65z" />
            <path fill="#FBBC05" d="M10.53 28.59c-.48-1.45-.76-2.99-.76-4.59s.27-3.14.76-4.59l-7.98-6.19C.92 16.46 0 20.12 0 24c0 3.88.92 7.54 2.56 10.78l7.97-6.19z" />
            <path fill="#34A853" d="M24 48c6.48 0 11.93-2.13 15.89-5.81l-7.73-6c-2.15 1.45-4.92 2.3-8.16 2.3-6.26 0-11.57-4.22-13.47-9.91l-7.98 6.19C6.51 42.62 14.62 48 24 48z" />
          </svg>
          <span>{{ copy.google }}</span>
        </span>
        <p class="text-ui text-base-content/70">
          {{ copy.newHere }} {{ copy.legal }}
        </p>
      </template>

      <template v-else-if="frame === 'consent' && tab?.consent">
        <div class="flex items-center gap-2">
          <span class="grid size-10 shrink-0 place-items-center rounded-field border border-base-300 bg-base-200">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" class="size-5 shrink-0">
              <rect x="2" y="4" width="20" height="16" rx="2" /><path d="M10 4v4" /><path d="M2 8h20" /><path d="M6 4v4" />
            </svg>
          </span>
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" class="size-4 shrink-0 text-base-content/70">
            <path d="M5 12h14" /><path d="m12 5 7 7-7 7" />
          </svg>
          <span class="brand-tile grid size-10 place-items-center rounded-field bg-primary text-lg font-semibold text-primary-content">{{ initial }}</span>
        </div>
        <div class="flex flex-col gap-2">
          <p class="text-2xl font-semibold text-balance break-words">
            {{ tab.consent.title }}
          </p>
        </div>
        <div class="flex items-center gap-2 border-y border-base-300 py-2 text-ui">
          <span class="min-w-0">{{ copy.signedInAs }} <span class="font-medium break-all">{{ copy.email }}</span></span>
        </div>
        <div class="flex flex-col gap-2">
          <p class="text-ui font-semibold">
            {{ tab.consent.willBeAble }}
          </p>
          <ul class="flex flex-col gap-1.5 text-sm">
            <li
              v-for="(scope, i) in tab.consent.scopes"
              :key="scope"
              class="scope-row flex items-start gap-2"
              :class="{ 'is-shown': shown }"
              :style="{ '--i': i }"
            >
              <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" class="size-4 shrink-0">
                <path d="M2.586 17.414A2 2 0 0 0 2 18.828V21a1 1 0 0 0 1 1h3a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h1a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h.172a2 2 0 0 0 1.414-.586l.814-.814a6.5 6.5 0 1 0-4-4z" />
                <circle cx="16.5" cy="7.5" r=".5" fill="currentColor" />
              </svg>
              <span class="min-w-0 flex-1">{{ scope }}</span>
            </li>
          </ul>
        </div>
        <div class="flex flex-wrap gap-2">
          <span class="btn flex-1">{{ copy.cancel }}</span>
          <span data-allow class="btn btn-primary flex-1" :class="{ 'is-pressing': pressing === 'allow' }">{{ copy.allow }}</span>
        </div>
      </template>

      <template v-else-if="frame === 'issued'">
        <div class="flex flex-col items-center gap-4 py-8 text-center">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.75"
            stroke-linecap="round"
            stroke-linejoin="round"
            class="issued-check size-12 shrink-0 text-success"
            :class="{ 'is-shown': shown }"
          >
            <circle cx="12" cy="12" r="10" /><path d="m16 9-5.5 5.5L8 12" />
          </svg>
          <p class="text-lg font-semibold">
            {{ copy.returning }}
          </p>
        </div>
      </template>

      <template v-else-if="frame === 'portal' && portal">
        <p class="text-2xl font-semibold">
          {{ portal.nav[3] }}
        </p>
        <ul class="flex flex-col gap-2">
          <li
            v-for="(app, i) in portal.apps"
            :key="app"
            class="portal-row flex items-center justify-between gap-3 rounded-box border border-base-300 bg-base-100 p-3"
            :class="{ 'is-removing': removing && i === 1 }"
          >
            <span class="flex min-w-0 items-center gap-2 font-medium">
              <span class="grid size-8 shrink-0 place-items-center rounded-field border border-base-300 bg-base-200 text-xs">{{ app.charAt(0) }}</span>
              <span class="truncate">{{ app }}</span>
            </span>
            <span
              class="btn btn-ghost btn-sm shrink-0"
              :data-disconnect="i === 1 ? '' : undefined"
              :class="{ 'is-pressing': pressing === 'disconnect' && i === 1 }"
            >
              <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="size-4 shrink-0 text-error">
                <path d="m19 5 3-3" /><path d="m2 22 3-3" /><path d="M6.3 20.3a2.4 2.4 0 0 0 3.4 0L12 18l-6-6-2.3 2.3a2.4 2.4 0 0 0 0 3.4Z" /><path d="M7.5 13.5 10 11" /><path d="M10.5 16.5 13 14" /><path d="m12 6 6 6 2.3-2.3a2.4 2.4 0 0 0 0-3.4l-2.6-2.6a2.4 2.4 0 0 0-3.4 0Z" />
              </svg>
              {{ portal.disconnect }}
            </span>
          </li>
        </ul>
      </template>
    </div>
  </div>
</template>
