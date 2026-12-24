<script setup lang="ts">
import plexSans400 from '@fontsource/ibm-plex-sans/files/ibm-plex-sans-latin-400-normal.woff2?url';
import plexSans600 from '@fontsource/ibm-plex-sans/files/ibm-plex-sans-latin-600-normal.woff2?url';
import { useHead } from '@unhead/vue';
import './styles/main.css';

useHead({
  link: [plexSans400, plexSans600].map(href => ({
    rel: 'preload',
    as: 'font',
    type: 'font/woff2',
    href,
    crossorigin: '',
  })),
});
</script>

<template>
  <RouterView />
</template>
