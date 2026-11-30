import QUnit, { module, test } from 'qunit';
import { click, currentURL, visit } from '@ember/test-helpers';
import { setupApplicationTest } from 'koroku-console/tests/helpers';
import { serveConsole } from 'koroku-console/tests/helpers/console';
import { installFakes, type Fakes } from 'koroku-console/tests/helpers/fakes';
import { RouteCodeError } from 'koroku-console/utils/route-code';

interface RouteBundle {
  names: string[];
  load: () => Promise<unknown>;
}

/** Makes loading the code of a route fail until the returned function is
 * called, as when the file is gone from the server. */
function loseCodeOf(route: string): () => void {
  const { _embroiderRouteBundles_: bundles } = globalThis as unknown as {
    _embroiderRouteBundles_: RouteBundle[];
  };
  const bundle = bundles.find((entry) => entry.names.includes(route));
  if (!bundle) throw new Error(`${route} is not loaded on demand`);
  const load = bundle.load;
  bundle.load = () => Promise.reject(new RouteCodeError(new TypeError()));
  return () => {
    bundle.load = load;
  };
}

// The code of a screen is loaded when the screen is first opened. A page
// that was loaded before koroku was updated asks for files that are gone;
// it then loads itself again at the address the reader was going to.
module('Acceptance | route code', function (hooks) {
  setupApplicationTest(hooks);

  let fakes: Fakes;
  let restore: () => void = () => {};

  // While a transition is under way, the links ask the router whether they
  // point at its target, and each answer loads the route's code once more.
  // Nothing waits for those loads, so their failures reach the page as
  // unhandled rejections next to the one the transition reports.
  const report = QUnit.onUncaughtException;

  hooks.beforeEach(function () {
    fakes = installFakes(this.owner);
    serveConsole(fakes);
    QUnit.onUncaughtException = (error: unknown) => {
      if (!(error instanceof RouteCodeError)) report(error);
    };
  });

  hooks.afterEach(function () {
    restore();
    QUnit.onUncaughtException = report;
  });

  test('a tab whose code is gone is loaded again at its address', async function (assert) {
    await visit('/apps/blog');
    restore = loseCodeOf('app.deploy');

    await click('[data-test-tab="deploy"]');

    assert.deepEqual(fakes.browser.assigned, ['/apps/blog/deploy']);
    assert.strictEqual(fakes.browser.reloads, 0);
    assert.strictEqual(currentURL(), '/apps/blog', 'the screen stays');
  });

  test('a screen whose code is gone is loaded again at its address', async function (assert) {
    await visit('/');
    restore = loseCodeOf('system');

    await click('[data-test-nav="system"]');

    assert.deepEqual(fakes.browser.assigned, ['/system']);
  });

  test('a failure while the page itself loads does not load it again', async function (assert) {
    restore = loseCodeOf('security');

    await assert.rejects(visit('/security'), RouteCodeError);

    assert.deepEqual(fakes.browser.assigned, []);
    assert.strictEqual(fakes.browser.reloads, 0);
  });
});
