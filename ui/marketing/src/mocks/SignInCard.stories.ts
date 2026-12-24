import type { Meta, StoryObj } from '@storybook/vue3-vite';
import { brand, card, portal, tabs } from './fixtures';
import SignInCard from './SignInCard.vue';

const meta: Meta<typeof SignInCard> = {
  title: 'Mocks/SignInCard',
  component: SignInCard,
  args: { frame: 'signin', tab: tabs[0]!, copy: card, portal },
  render: args => ({
    components: { SignInCard },
    setup: () => ({ args }),
    template: `<div class="stage grid place-items-center p-6" aria-hidden="true"><SignInCard v-bind="args" /></div>`,
  }),
};
export default meta;

type Story = StoryObj<typeof SignInCard>;

export const Signin: Story = {};
export const Consent: Story = { args: { frame: 'consent' } };
export const ConsentMcp: Story = { args: { frame: 'consent', tab: tabs[1]! } };
export const Issued: Story = { args: { frame: 'issued' } };
export const Portal: Story = { args: { frame: 'portal', tab: tabs[2]! } };
export const PressingGoogle: Story = { args: { pressing: 'google' } };
export const PressingDisconnect: Story = { args: { frame: 'portal', tab: tabs[2]!, pressing: 'disconnect' } };
export const BrandRust: Story = { args: { brand: brand.tenants[0]! } };
export const BrandIndigo: Story = { args: { brand: brand.tenants[1]! } };
export const BrandYellow: Story = { args: { brand: brand.tenants[2]! } };
