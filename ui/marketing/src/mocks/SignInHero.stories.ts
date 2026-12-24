import type { Meta, StoryObj } from '@storybook/vue3-vite';
import { hero } from './fixtures';
import SignInHero from './SignInHero.vue';

const meta: Meta<typeof SignInHero> = {
  title: 'Mocks/SignInHero',
  component: SignInHero,
  args: { copy: hero },
  render: args => ({
    components: { SignInHero },
    setup: () => ({ args }),
    template: `<div class="mx-auto max-w-6xl p-6"><SignInHero v-bind="args" /></div>`,
  }),
};
export default meta;

type Story = StoryObj<typeof SignInHero>;

export const FrameSignin: Story = { args: { frame: 'signin' } };
export const FrameConsent: Story = { args: { frame: 'consent' } };
export const FrameIssued: Story = { args: { frame: 'issued' } };
export const FramePortal: Story = { args: { frame: 'portal' } };
export const FrameFinal: Story = { args: { frame: 'final' } };
export const TabMcp: Story = { args: { frame: 'consent', tab: 1 } };
export const Looping: Story = {};
export const Mobile: Story = { globals: { viewport: { value: 'mobile' } } };
export const ReducedMotion: Story = { globals: { motion: 'reduce' } };
