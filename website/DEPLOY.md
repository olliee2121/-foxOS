# Deploying the olfoxOS project website

The website is a static multi-page site. It does not need a server-side runtime.

## Quick deployment

1. Extract `olfoxOS-1.2.0-website-deployment.zip`.
2. Publish the contents of the `website/` directory to the static host's document root.
3. Also place the separately downloaded `olfoxOS-1.2.0-website-deployment.zip` into the published `downloads/` directory. A self-contained ZIP cannot contain a copy of itself.
4. Check that the download files and checksum file appear under `/downloads/`.
5. Test the home, Features, Themes, Downloads, Documentation and AI pages from a private browser window.

The site contains direct download links for the development kit, source archive, O-foxOS source kit, offline docs, cross-architecture utilities and deployment bundle. It also links to the GitHub repository and GitHub Releases. The published GitHub repository may lag the local development package until a maintainer uploads the files.

## GitHub Pages

The `website/` directory can be used as the published static source directory if the repository's Pages configuration supports selecting it. Otherwise publish the extracted contents of `website/` from the default Pages branch. The current assistant web UI is a separate local service and is not hosted by GitHub Pages.

## Safety

Do not put provider API keys, private logs, model weights, user settings or personal data into the website repository. The website is public static content. No cloud API key is required to browse it.
