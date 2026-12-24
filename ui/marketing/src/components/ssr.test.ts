import type { Component } from 'vue';
import { describe, expect, it } from 'vite-plus/test';
import { createSSRApp, h } from 'vue';
import { renderToString } from 'vue/server-renderer';
import CopyPromptBar from './CopyPromptBar.vue';
import FaqList from './FaqList.vue';
import FeatureBlock from './FeatureBlock.vue';
import PhraseRotator from './PhraseRotator.vue';

async function render(component: Component, props: Record<string, unknown> = {}) {
  return renderToString(createSSRApp({ render: () => h(component, props) }));
}

describe('components render on the server', () => {
  it('PhraseRotator renders, no data-inview', async () => {
    const html = await render(PhraseRotator, { phrases: ['a', 'b'] });
    expect(html).toContain('<span class="sr-only">a</span>');
    expect(html).not.toContain('data-inview');
  });

  it('CopyPromptBar renders', async () => {
    const html = await render(CopyPromptBar, { prompt: 'p://x', copyLabel: 'C', copiedLabel: 'D', manualLabel: 'M', hint: 'H' });
    expect(html).toContain('p://x');
    expect(html).not.toContain('data-inview');
  });

  it('FeatureBlock and FaqList render', async () => {
    const block = await render(FeatureBlock, { title: 'T', body: 'B' });
    const faq = await render(FaqList, { title: 'F', items: [{ q: 'Q', a: 'A' }] });
    for (const html of [block, faq]) {
      expect(html).not.toContain('data-inview');
    }
    expect(faq).toContain('<details');
  });
});
