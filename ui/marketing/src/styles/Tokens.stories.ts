import type { Meta, StoryObj } from '@storybook/vue3-vite';

const colors = [
  'base-100',
  'base-200',
  'base-300',
  'base-content',
  'primary',
  'secondary',
  'accent',
  'neutral',
  'info',
  'success',
  'warning',
  'error',
];
const scale = [
  { token: 'display-1', className: 'font-display text-display-1 font-semibold' },
  { token: 'display-2', className: 'font-display text-display-2 font-semibold' },
  { token: 'h3', className: 'text-h3 font-semibold' },
  { token: 'lead', className: 'text-lead' },
  { token: 'ui', className: 'text-ui' },
  { token: 'eyebrow', className: 'font-mono text-eyebrow font-medium uppercase' },
  { token: 'mono', className: 'font-mono' },
];

const meta: Meta = { title: 'Tokens' };
export default meta;

export const Tokens: StoryObj = {
  render: () => ({
    setup: () => ({ colors, scale }),
    template: `
      <div class="space-y-10 p-6">
        <div class="grid grid-cols-2 gap-4 md:grid-cols-4">
          <div v-for="c in colors" :key="c" class="rounded-box border border-base-300 p-3">
            <div class="h-12 rounded-field" :style="{ background: 'var(--color-' + c + ')' }"></div>
            <p class="mt-2 font-mono text-sm">{{ c }}</p>
          </div>
        </div>
        <div class="space-y-4">
          <p v-for="s in scale" :key="s.token" :class="s.className">{{ s.token }}: The quick brown fox</p>
        </div>
        <div class="flex gap-4">
          <a class="btn btn-primary btn-lg" href="#">Primary</a>
          <a class="btn btn-lg btn-ghost hairline" href="#">Secondary</a>
          <span class="badge badge-ghost hairline font-mono text-eyebrow">01 / EYEBROW</span>
        </div>
        <div class="card bg-base-100 hairline shadow-card p-6">shadow-card</div>
        <div class="card bg-base-100 hairline shadow-pop p-6">shadow-pop</div>
        <div class="stage p-6">stage</div>
        <div class="card bg-neutral text-neutral-content p-6 font-mono"><span class="text-(--teal-soft)">iss</span> https://othra.altalune.id/p/acme</div>
      </div>`,
  }),
};
