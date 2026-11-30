/**
 * The code of most screens is loaded when their route is first entered
 * (`splitAtRoutes` in ember-cli-build.mjs), from a file whose name carries
 * the hash of its content. koroku embeds one build of the console, so a
 * page that was loaded before koroku was updated asks for files that are
 * gone.
 */

/** The code of a route could not be loaded. */
export class RouteCodeError extends Error {
  constructor(cause: unknown) {
    super('the code of the route could not be loaded', { cause });
    this.name = 'RouteCodeError';
  }
}

interface RouteBundle {
  names: string[];
  load: () => Promise<unknown>;
}

/**
 * Makes every failure to load a route's code a `RouteCodeError`. What the
 * import itself rejects with differs by browser and says nothing a caller
 * could tell from any other error.
 */
export function markRouteCodeFailures(): void {
  const { _embroiderRouteBundles_: bundles } = globalThis as {
    _embroiderRouteBundles_?: RouteBundle[];
  };
  for (const bundle of bundles ?? []) {
    const load = bundle.load;
    bundle.load = () =>
      load().catch((cause: unknown) => {
        throw new RouteCodeError(cause);
      });
  }
}
