# Cinama web branding

The interface uses the Cinama palette and expects the two supplied SVGs in Vite's public asset directory:

- Copy `logoOne.svg` to `web/public/logo-one.svg` for the larger site logo.
- Copy `logoTwo.svg` to `web/public/logo-two.svg` for the browser tab icon.

The header falls back to a Cinama wordmark if `logo-one.svg` is missing. These are static brand assets only; no SVG content is embedded into the frontend source.