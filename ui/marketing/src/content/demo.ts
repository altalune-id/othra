import type { Tenant } from './types';

export const demo = {
  appClaims: [
    { k: 'iss', v: 'https://othra.altalune.id/p/acme' },
    { k: 'sub', v: 'eKq4Zt8WmXr2Hc7NpVb3d' },
    { k: 'aud', v: 'https://api.acme.example' },
    { k: 'scope', v: 'profile orders:read' },
    { k: 'exp', v: '+15 min' },
  ],
  email: 'ana@acme.example',
  clientId: 'Wd7HkQ3tXz9pRmB4vNc2s',
  identifier: 'https://mcp.acme.example/mcp',
  host: 'claude.ai',
  pickerUrl: 'othra.altalune.id/o/acme/projects/acme/clients/new',
  serverUrl: 'othra.altalune.id/o/acme/projects/acme/resource-servers',
  portalUrl: 'othra.altalune.id/p/acme/account',
  portalApps: ['Acme', 'Acme Support', 'Acme for iOS'],
  image: 'ghcr.io/altalune-id/othra',
  tenants: [
    { name: 'Acme', primary: '#9a3412', onPrimary: '#ffffff' },
    { name: 'Lumen', primary: '#4338ca', onPrimary: '#ffffff' },
    { name: 'Kopi Kita', primary: '#facc15', onPrimary: '#000000' },
  ] as Tenant[],
  standards: ['OAuth 2.1', 'OpenID Connect', 'PKCE', 'Protected resource metadata (RFC 9728)', 'Client ID metadata documents (CIMD)', 'Token introspection', 'JWKS key rotation'],
};
