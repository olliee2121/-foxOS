(async function () {
  const state = document.getElementById('release-state');
  const name = document.getElementById('release-name');
  const notes = document.getElementById('release-notes');
  const link = document.getElementById('release-link');
  const date = document.getElementById('release-date');
  try {
    const response = await fetch('https://api.github.com/repos/olliee2121/-foxOS/releases/latest', {headers:{Accept:'application/vnd.github+json'}});
    if (!response.ok) throw new Error('No published release is available yet.');
    const release = await response.json();
    state.textContent = release.prerelease ? 'Pre-release' : 'Published';
    name.textContent = release.name || release.tag_name || 'GitHub release';
    notes.textContent = (release.body || 'No release notes were provided.').slice(0,240);
    link.href = release.html_url;
    link.textContent = 'Release details and downloads ↗';
    date.textContent = release.published_at ? new Date(release.published_at).toLocaleDateString() : 'Published release';
  } catch (error) {
    state.textContent = 'Source first';
    name.textContent = 'olfoxOS 1.0.0';
    notes.textContent = 'There is no published GitHub release yet. Development builds are not installation-ready.';
    link.href = 'https://github.com/olliee2121/-foxOS/releases';
    date.textContent = 'No signed installer image published';
  }
})();
