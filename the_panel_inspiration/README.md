# 🎭 The Panel — Business Idea Evaluator

Submit a business idea. Five AI expert investors debate whether it works.

## Quick Start
bun run build.js --key sk-or-your-openrouter-key
python3 -m http.server 3000

Open http://localhost:3000

## Deploy to GitHub Pages
git add index.html .nojekyll README.md
git commit -m "deploy"
gh repo create the-panel --public --source=. --push

Settings → Pages → main → root → Save
