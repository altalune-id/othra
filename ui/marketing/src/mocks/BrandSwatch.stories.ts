import type { Meta, StoryObj } from '@storybook/vue3-vite';
import BrandSwatch from './BrandSwatch.vue';

const meta: Meta<typeof BrandSwatch> = {
  title: 'Mocks/BrandSwatch',
  component: BrandSwatch,
  args: { name: 'Acme', hex: '#9a3412', active: false },
  render: args => ({
    components: { BrandSwatch },
    setup: () => ({ args }),
    template: `<div class="p-6" aria-hidden="true"><BrandSwatch v-bind="args" /></div>`,
  }),
};
export default meta;

export const Default: StoryObj<typeof BrandSwatch> = {};
export const Active: StoryObj<typeof BrandSwatch> = { args: { active: true } };
