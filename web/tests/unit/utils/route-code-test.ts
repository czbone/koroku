import { module, test } from 'qunit';
import {
  markRouteCodeFailures,
  RouteCodeError,
} from 'koroku-console/utils/route-code';

interface RouteBundle {
  names: string[];
  load: () => Promise<unknown>;
}

module('Unit | Utility | route-code', function (hooks) {
  const scope = globalThis as unknown as {
    _embroiderRouteBundles_?: RouteBundle[];
  };
  let bundles: RouteBundle[] | undefined;

  hooks.beforeEach(function () {
    bundles = scope._embroiderRouteBundles_;
  });

  hooks.afterEach(function () {
    scope._embroiderRouteBundles_ = bundles;
  });

  test('a failed load becomes a RouteCodeError that keeps the cause', async function (assert) {
    const cause = new TypeError('Failed to fetch dynamically imported module');
    const modules = { default: {} };
    scope._embroiderRouteBundles_ = [
      { names: ['gone'], load: () => Promise.reject(cause) },
      { names: ['there'], load: () => Promise.resolve(modules) },
    ];

    markRouteCodeFailures();
    const [gone, there] = scope._embroiderRouteBundles_;

    await assert.rejects(
      gone!.load(),
      (error: unknown) =>
        error instanceof RouteCodeError && error.cause === cause,
    );
    assert.strictEqual(await there!.load(), modules);
  });

  test('a build without routes loaded on demand is left alone', function (assert) {
    scope._embroiderRouteBundles_ = undefined;
    markRouteCodeFailures();
    assert.strictEqual(scope._embroiderRouteBundles_, undefined);
  });
});
