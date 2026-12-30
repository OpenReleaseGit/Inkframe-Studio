// The project's own pages on GitHub. The server opens these and nothing else.
const REPO = 'https://github.com/OpenReleaseGit/Inkframe-Studio';
const form = (name) => `${REPO}/issues/new?template=${name}.yml`;
export const LINKS = { maker: 'https://github.com/OpenReleaseGit', repo: REPO, bug: form('bug'), feature: form('feature') };
// The forms in .github/ISSUE_TEMPLATE have fields with these ids, so they open with them filled in.
export const filled = (to, facts) => (['bug', 'feature'].includes(to) ? `${LINKS[to]}&${new URLSearchParams(facts)}` : LINKS[to]);
