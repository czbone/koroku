import EmberApp from 'ember-cli/lib/broccoli/ember-app.js';
import { compatBuild } from '@embroider/compat';

export default async function (defaults) {
  const { buildOnce } = await import('@embroider/vite');

  const app = new EmberApp(defaults, {
    // Add options here
  });

  return compatBuild(app, buildOnce, {
    // Needed for splitting: only what a module imports goes into its file.
    staticInvokables: true,
    // The code of these routes is loaded when they are first entered, the
    // app detail and the system screens one file per tab. What every visit
    // starts with (login, the app list) stays in the first file.
    splitAtRoutes: [
      'new-app',
      'app',
      /^app\./,
      'system',
      /^system\./,
      'security',
    ],
  });
}
