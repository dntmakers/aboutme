// @vitest-environment node

import { Buffer } from 'node:buffer';
import { renderDevBadge } from 'nuxt/internal/dev-error';
import { describe, expect, it } from 'vitest';

import {
  externalizeNuxtBootstrap,
  stripNuxtDevErrorBadge,
} from '../server/utils/cspExternalize';

describe('Nuxt CSP bootstrap externalizer', () => {
  it('moves executable config and payload bytes out of inline scripts', () => {
    const config = '{"app":{"baseURL":"/","buildId":"fixed"}}';
    const payload = '[["Reactive",1],{"unsafe":"<tag>"}]';
    const html = [
      '<main>safe</main>',
      `<script>window.__NUXT__={};window.__NUXT__.config=${config}</script>`,
      '<script type="application/json" data-nuxt-data="nuxt-app"',
      ` data-ssr="true" id="__NUXT_DATA__">${payload}</script>`,
    ].join('');

    const output = externalizeNuxtBootstrap(html);
    expect(output).not.toContain('<script>');
    expect(output).not.toContain('type="application/json"');
    expect(output).toContain('<script src="/csp-bootstrap.js"></script>');
    const encoded = [...output.matchAll(/content="([A-Za-z0-9+/=]+)"/g)]
      .map((match) => Buffer.from(match[1]!, 'base64').toString('utf8'));
    expect(encoded).toEqual([config, payload]);
  });

  it('leaves non-Nuxt bodies unchanged and rejects partial bootstraps', () => {
    expect(externalizeNuxtBootstrap('<main>plain</main>'))
      .toBe('<main>plain</main>');
    expect(() => externalizeNuxtBootstrap(
      '<script>window.__NUXT__={};window.__NUXT__.config={}</script>',
    )).toThrow('Nuxt bootstrap must contain config and payload together.');
  });

  it('strips the Nuxt dev error badge with or without a nonce',
    async () => {
      const themeScript = '<script src="/theme-bootstrap.js"></script>';
      const jsonLd = '<script type="application/ld+json">'
        + '{"@context":"https://schema.org","@type":"WebSite"}</script>';

      for (const nonce of [undefined, 'test-nonce-123']) {
        const badge = await renderDevBadge({
          cwd: '/app',
          channel: '/__nuxt_error',
          ...(nonce === undefined ? {} : { nonce }),
        });
        expect(badge).toContain('window.__NUXT_DEV_ERROR__=');
        expect(badge).toContain('/badge.js');
        if (nonce !== undefined) {
          expect(badge).toContain(`nonce="${nonce}"`);
        }

        expect(stripNuxtDevErrorBadge([themeScript, badge])).toEqual([
          themeScript,
        ]);
        expect(
          stripNuxtDevErrorBadge([`${themeScript}${badge}${jsonLd}`]),
        ).toEqual([`${themeScript}${jsonLd}`]);
      }

      const reorderedNonce = [
        '<script nonce="n1">window.__NUXT_DEV_ERROR__={"requestId":"1"}'
        + '</script>',
        '<script nonce="n1" type="application/json">{"overlay":{}}</script>\n',
        '<script nonce="n1" src="/__nuxt_error/badge.js?v=1" defer></script>',
      ].join('');
      expect(
        stripNuxtDevErrorBadge([`${themeScript}${reorderedNonce}${jsonLd}`]),
      ).toEqual([`${themeScript}${jsonLd}`]);
    });

  it('fails closed when Nuxt dev error badge loader markup does not match',
    async () => {
      const badge = await renderDevBadge({
        cwd: '/app',
        channel: '/__nuxt_error',
      });
      const unexpectedLoader = badge.replace(
        '<script defer ',
        '<script type="module" ',
      );
      expect(unexpectedLoader).not.toBe(badge);
      expect(() => stripNuxtDevErrorBadge([unexpectedLoader]))
        .toThrow('Nuxt dev error badge');

      const inlineOnly = badge.slice(0, badge.indexOf('</script>') + 9);
      expect(() => stripNuxtDevErrorBadge([inlineOnly]))
        .toThrow('Nuxt dev error badge');
    });
});
