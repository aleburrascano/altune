`icons` owns how the web app draws an icon: one `<Icon name>` component over the paths generated from `packages/icons`.

`<Icon name="play" />` draws the Lucide drawing that `packages/icons/icons.json` names for `play`, as an inline `<svg>` in `currentColor`, so the icon takes the colour of the text around it. The names are the ones the iOS app uses (`Icon.play` there), so a feature has the same meaning on both platforms. `name` is a union of the generated names: a name that is not in `icons.json` does not compile.

An icon is decoration. It is `aria-hidden`, so the control that holds it must carry its own text or `aria-label`.

## Must not

- Take markup from a caller. The component draws only the generated shapes, and renders them as elements, never as an HTML string.
- Edit `src/generated/icons.ts`. Add the icon to `packages/icons/icons.json`, put its svg in `packages/icons/svg/`, and run `npm run build` there.
