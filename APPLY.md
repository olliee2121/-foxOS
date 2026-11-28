# Apply the cloud-build fix

Base commit expected: `4e65abd43880f075960f2498d57c92eeeee190b1`.

1. Copy the `.github` and `scripts` directories from this bundle into the root of your `-foxOS` clone, replacing the matching files.
2. Review the changes:

   ```powershell
   git diff --check
   git diff --stat
   git diff
   ```

3. Commit and push:

   ```powershell
   git add .github/workflows/release-packages.yml .github/workflows/validate.yml scripts/package-devkit.sh
   git commit -m "Fix cloud build execution and Node 24 actions"
   git push origin main
   ```

The changes do not force-push or rewrite history. If your local `main` is not based on the expected commit, first inspect and merge/rebase deliberately rather than overwriting newer work.
