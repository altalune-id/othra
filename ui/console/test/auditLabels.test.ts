import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import enUS from '../i18n/locales/en-US.json';
import idID from '../i18n/locales/id-ID.json';

const internal = fileURLToPath(new URL('../../../internal', import.meta.url));
const action = /"((?:apikey|client|end_user|invite|limit|member|org|resource_server|role|signing_key|support|upstream|user)\.[a-z_]+)"/g;

// Webhook event types and limit keys share the shape but are not audit actions.
const actions = [...new Set(readdirSync(internal, { recursive: true, encoding: 'utf8' })
  .filter(f => f.endsWith('.go') && !f.endsWith('_test.go') && !/kernel\/(?:events|limits)\/|testdata\//.test(f))
  .flatMap(f => [...readFileSync(`${internal}/${f}`, 'utf8').matchAll(action)].map(m => m[1]!)))];

describe('activity labels', () => {
  it('finds the actions the backend writes', () => {
    expect(actions).toEqual(expect.arrayContaining(['apikey.created', 'client.secret_rotated', 'signing_key.rotated', 'support.renewed']));
  });

  it.each([['en-US', enUS], ['id-ID', idID]] as [string, Record<string, string>][])('names every one in %s', (_, messages) => {
    expect(actions.filter(a => !messages[`activity.action_${a.replaceAll('.', '_')}`])).toEqual([]);
  });
});
