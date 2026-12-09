# Brand assets

`rest-api-logo.svg` is the editable master (Inkscape) for the project mark. The
mark is a gear ring around a d20.

The published assets in `docs/static/img/` come from this master:

| File | Use | Notes |
| --- | --- | --- |
| `logo.svg` | Docusaurus navbar (light theme) | ink `#16181d` |
| `logo-dark.svg` | Docusaurus navbar (dark theme, via `srcDark`) | ink `#f5f6f7` |
| `favicon.svg` | Site favicon | adapts via `prefers-color-scheme`, heavier d20 stroke so it stays clear at 16 to 32 px |
| `social-card.png` | `og:image` (1200×630) | dark plate, `logo-dark.svg` + title |

`frontend/public/favicon.svg` is a byte-identical copy of `docs/static/img/favicon.svg`.
The docs site and the Astro dashboard are separate builds with separate asset
roots, thus each build needs its own copy. When the mark changes, keep the two
files the same.

A person optimised each derived file by hand:

- It does not have the unused layers of the master.
- It has a simpler gear outline.
- Its canvas is square, at `0 0 261.8 261.8`.
- Its d20 stroke weight suits its size.

To change the shape, edit the master. Then make the derived files again.
