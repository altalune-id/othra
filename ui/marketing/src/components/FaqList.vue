<script setup lang="ts">
defineProps<{ title: string, items: { q: string, a: string }[] }>();

defineSlots<Record<`item-${number}`, (() => unknown) | undefined>>();
</script>

<template>
  <div class="mx-auto max-w-3xl">
    <h2 class="text-center font-display text-display-2 font-semibold">
      {{ title }}
    </h2>
    <div class="join join-vertical mt-10 w-full bg-base-100">
      <details
        v-for="(item, i) in items"
        :key="item.q"
        class="collapse collapse-plus join-item border border-base-300"
      >
        <summary class="collapse-title text-lg font-semibold">
          {{ item.q }}
        </summary>
        <div class="collapse-content">
          <slot :name="`item-${i + 1}`">
            <p>{{ item.a }}</p>
          </slot>
        </div>
      </details>
    </div>
  </div>
</template>
