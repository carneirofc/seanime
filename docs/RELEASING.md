# Cutting a release

The version scheme and the channels are described in [`DISTRIBUTION.md`](DISTRIBUTION.md).

## 1. Prepare `main`

In one commit, `chore(release): vX.Y.Z-fork.N`:

- set `Version` in `internal/constants/constants.go` to `X.Y.Z-fork.N`;
- rename `## Unreleased` in `CHANGELOG.md` to `## vX.Y.Z-fork.N`. That section becomes the
  release notes.

Push it and wait for Lint, Test and Security to pass.

## 2. Dry run (when packaging or the workflow changed)

*Actions > Release Draft > Run workflow*, or:

```sh
gh workflow run release-draft-new.yml --ref <branch>
```

A run from a branch builds everything, but pushes no image, signs nothing and creates no
release. The result is the `assembled` artifact.

For a single platform, locally:

```sh
pnpm install && pnpm run build:web && pnpm run build:embed
packaging/release/build.sh linux-amd64            # dist/release/, see --help
dist/release/bin/linux-amd64/seanime -h           # the header shows the version
```

## 3. Tag

```sh
git switch main && git pull
git tag -a vX.Y.Z-fork.N -m vX.Y.Z-fork.N
git push origin vX.Y.Z-fork.N                     # only this tag: --tags would push upstream's too
```

The workflow stops early if the tag has another form, and warns if `constants.go` does not
match it.

## 4. Review the draft

The draft appears under *Releases* when the workflow is done. Check that:

- the notes are this version's, and the 12 files are there (more with GPG signatures);
- a download verifies and starts:

  ```sh
  gh release download vX.Y.Z-fork.N --dir /tmp/rc && cd /tmp/rc
  sha256sum -c SHA256SUMS
  gh attestation verify seanime-*_Linux_x86_64.tar.gz --repo carneirofc/seanime
  tar -xzf seanime-*_Linux_x86_64.tar.gz && ./seanime --datadir /tmp/rc/data --port 43999
  ```

## 5. Publish

Publish the draft with *Set as the latest release* checked and *Set as a pre-release*
**unchecked**: the self-updater ignores pre-releases. From here every installation is offered
the update, and Release Published moves the image's `latest` tag.

## If something goes wrong

- **The workflow failed**: *Re-run failed jobs*. A re-run replaces its own draft.
- **The draft is bad**: delete the draft and the tag
  (`git push --delete origin vX.Y.Z-fork.N`), fix, and tag again. The new run overwrites the
  image tag.
- **A published release is bad**: do not touch its files or its tag, because people already
  have them. Publish `fork.N+1`.

## One-time repository setup

- After the first tag, make the package public: *Packages > seanime > Package settings > Change
  visibility*. New GHCR packages start private.
- *Settings > Releases > Enable release immutability*, so that a published release and its tag
  cannot be changed any more.
- *Settings > Rules*: a tag ruleset for `v*-fork.*` that limits who may create, move and delete
  those tags. Pushing one is what publishes an image.
- Optional: the secrets `APPIMAGE_GPG_PRIVATE_KEY` and `APPIMAGE_GPG_PASSPHRASE`.
