# Cloud build and release pipeline

The developer-package workflow runs on pushes to `main`, pull requests, version tags and manual `workflow_dispatch`. It uses Node.js 24-compatible GitHub Actions, avoids a Go dependency cache while `go.sum` is absent, invokes shell scripts explicitly through Bash and builds/tests the USB flasher and VPN manager before packaging the developer kit.

The cloud build verifies Go tests/race tests/vet, Python metadata tests, shell syntax, native CMake/CTest and Java OFXIMG tests. It builds Go tools for AMD64, ARM64 and RISC-V64, creates a native Linux x86-64 flasher helper for the hosted runner, packages the Java flasher UI, Windows helper, source/demo fixture and the Java VPN manager, then produces checksums and a build manifest. The tagged release job downloads only the artifact produced by the successful build job and attaches those files to the GitHub Release.

A successful workflow proves the listed build and unit/integration checks on the GitHub runner. It does not prove a bootable olfoxOS installer, daily-driver reliability, Secure Boot signatures, recovery/rollback, GPU acceleration, suspend/resume or hardware compatibility. This workflow does not emit a bootable OS image. The old manual `build.yml` workflow targeted the earlier Labwc/GTK stage rather than the requested `ofox-win` desktop, so it is removed from this update rather than being presented as a verified OS installer pipeline.

To trigger a cloud build after applying and pushing the update, open the repository's Actions tab and run **Build olfoxOS downloadable packages**, or push a commit to `main`. For a release, push a version tag such as `v1.6.1` after the build on that commit has passed.
