# Artifact v1.0.0 (release commit 448c3672edf3d83c6cca288cfa04bfa833937e6c)

Binaries: `go build -buildvcs=true -trimpath -o artifact/ ./cmd/...` (exit 0, log build-binaries.log).

| Binary | SHA-256 | vcs.revision | vcs.modified |
|---|---|---|---|
| artifact/byznode | 86524087f2205869f87d932decac1873e9797789a916c89053aa877464dedb13 | 448c3672edf3d83c6cca288cfa04bfa833937e6c | true |
| artifact/consensusctl | dd940b37bfe09514580aebafaab19bbe7f6cb8605a6823c053e3434b506d0d0f | same | true |
| artifact/node | 3caf45d1f109b59d9522d52cd6443c6de10bdd8a6eff66b1e106314affba7aa4 | same | true |
| artifact/sim | 96a5979747bcadedea16ec6b86f339a384567b4ad7beeb66e14fad59d5e1a19b | same | true |

vcs.modified=true because the work tree had modified/untracked files under proven/ (factory metadata, proven/releases/), not code. No `dep` line in any build info (no third-party dependency).

Images (built one time with the compose target; no registry, so the image ID is the digest):

| Tag | Target | Image ID |
|---|---|---|
| consensus-node:local | honest | sha256:a7313f0873135fbeaee590b93d37419e0f36e1b3efd5032a082aecca39a0fe04 |
| consensus-byznode:local | byzantine | sha256:032e5d564f4e48a1b10ebe9d02fea33ee9b1dab5307c77130a522af3a0ad7238 |

Image ID files: artifact/consensus-node.iid, artifact/consensus-byznode.iid. Note: the compose-smoke check rebuilds the images through compose and re-tags them; the later "recheck" build gave different IDs (see summary.md). The IDs above are those of the first build, before compose-smoke.

SBOM (go version -m): sbom-byznode.txt, sbom-consensusctl.txt, sbom-node.txt, sbom-sim.txt. Checksums: sha256.txt.
Signature and provenance: none (no registry, no signing tool).
