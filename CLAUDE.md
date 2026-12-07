# goblst

Go binding for the BLST BLS12-381 signature library (module `github.com/trilitech/goblst`), a maintained copy of github.com/ecadlabs/goblst.

## Licensing

- goblst is a maintained copy of github.com/ecadlabs/goblst, which is licensed under Apache 2.0. It bundles BLST from github.com/supranational/blst in `blst/`, also licensed under Apache 2.0.
- `LICENSE` is the Apache 2.0 text, verbatim from upstream: never edit it. Our copyright and the attribution of upstream and bundled code go in `NOTICE`.
- Before importing anything from upstream (cherry-pick) or bumping the bundled BLST, check that its licence has not changed, and update `NOTICE` if needed. If the licence changed, stop and ask the maintainer.
- New prose (README, docs) is written by us, from the code and from Apache-licensed material only.
