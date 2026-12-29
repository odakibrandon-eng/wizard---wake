# The Wizard's Wake

A small, self-contained browser adventure. Explore four locations, fight through the wizard's guardians, and earn XP, levels, gold, and relics.

## Play online

[Play The Wizard's Wake](https://odakibrandon-eng.github.io/wizard---wake/)

## Play locally

Open `index.html` in a browser, or serve the folder with:

```sh
python -m http.server 4173
```

Then visit `http://localhost:4173`.

No build step or dependencies required.

## Agent-chain development milestone

The separate [`platform/chain`](platform/chain/README.md) workspace contains
the initial local-only development chain. The ecosystem architecture and
milestone boundaries are documented in
[`docs/architecture.md`](docs/architecture.md). These components do not alter
the game or its GitHub Pages deployment.
