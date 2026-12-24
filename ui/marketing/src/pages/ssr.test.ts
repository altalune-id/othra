import { headSymbol } from '@unhead/vue';
import { createHead } from '@unhead/vue/server';
import { describe, expect, it } from 'vite-plus/test';
import { defineComponent, h, provide } from 'vue';
import { hydrationWarnings } from '../shared/testing/hydrate';
import HomePage from './HomePage.vue';

const WithHead = defineComponent({
  props: { locale: { type: String, required: true } },
  setup(props) {
    provide(headSymbol, createHead());
    return () => h(HomePage, { locale: props.locale as 'en' | 'id' });
  },
});

describe('HomePage', () => {
  it.each(['en', 'id'] as const)('hydrates without a mismatch in %s', async (locale) => {
    expect(await hydrationWarnings(WithHead, { locale })).toEqual([]);
  });
});
