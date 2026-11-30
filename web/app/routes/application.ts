import Route from '@ember/routing/route';
import { action } from '@ember/object';
import { service } from '@ember/service';
import type RouterService from '@ember/routing/router-service';
import type RouteInfo from '@ember/routing/route-info';
import type Transition from '@ember/routing/transition';
import type BrowserService from 'koroku-console/services/browser';
import type SessionService from 'koroku-console/services/session';
import type ThemeService from 'koroku-console/services/theme';
import { RouteCodeError } from 'koroku-console/utils/route-code';

export default class ApplicationRoute extends Route {
  @service declare session: SessionService;
  @service declare router: RouterService;
  @service declare browser: BrowserService;
  @service declare theme: ThemeService;

  async beforeModel(transition: Transition): Promise<void> {
    // Creating the service applies a pinned theme; do it before anything
    // waits on the network.
    void this.theme.preference;

    // The OAuth callback redirects to `/?login_error=<code>` on refusal.
    const fromTransition = transition.to?.queryParams['login_error'];
    const code =
      typeof fromTransition === 'string'
        ? fromTransition
        : new URLSearchParams(this.browser.search).get('login_error');
    if (code) this.session.loginError = code;

    await this.session.load();

    if (!this.session.authenticated && transition.to?.name !== 'login') {
      this.router.replaceWith('login');
    }
  }

  /**
   * Loads the page again at the address a transition was heading for when
   * the code of its route is gone (utils/route-code.ts): the new page comes
   * from the build koroku serves now. Only a page that has shown a screen
   * can be older than that build, so a failure while the page itself loads
   * is left alone, which also keeps this from repeating.
   */
  @action
  error(error: unknown, transition: Transition): boolean {
    if (!(error instanceof RouteCodeError) || !transition.from) return true;
    const address = transition.to ? this.addressOf(transition.to) : null;
    if (address) this.browser.assign(address);
    else this.browser.reload();
    return false;
  }

  /** The URL of a route the router has not entered, or null when a
   * dynamic segment is only known to the route's own code. */
  private addressOf(to: RouteInfo): string | null {
    const chain: RouteInfo[] = [];
    for (let info: RouteInfo | null = to; info; info = info.parent) {
      chain.unshift(info);
    }
    const segments: string[] = [];
    for (const info of chain) {
      for (const name of info.paramNames) {
        const value = info.params?.[name];
        if (typeof value !== 'string') return null;
        segments.push(value);
      }
    }
    return this.router.urlFor(to.name, ...segments, {
      queryParams: to.queryParams,
    });
  }
}
