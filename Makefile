BLST_VERSION = v0.3.17
# Commit of tag ${BLST_VERSION} in github.com/supranational/blst. vendor and
# check-vendor use this commit, not the tag.
BLST_COMMIT = 54e6e55674722fc2797ebb4bbb71b26d881eb4b8

build:
	go build

vendor:
	rm -r blst
	git clone https://github.com/supranational/blst.git
	cd blst && git checkout --detach ${BLST_COMMIT}
	@if [ "$$(git -C blst rev-parse HEAD)" != "${BLST_COMMIT}" ]; then \
		echo "blst/ is not at commit ${BLST_COMMIT}"; \
		exit 1; \
	fi
	@# Fails if upstream moves or deletes tag ${BLST_VERSION}: re-check the
	@# release before changing BLST_VERSION or BLST_COMMIT.
	@if [ "$$(git -C blst rev-parse --verify "refs/tags/${BLST_VERSION}^{commit}")" != "${BLST_COMMIT}" ]; then \
		echo "tag ${BLST_VERSION} does not point to commit ${BLST_COMMIT}"; \
		exit 1; \
	fi
	rm -fr blst/.git blst/.github blst/go.mod
	cd blst/bindings && rm -r c# emscripten go java node.js python rust zig

# Re-vendor BLST and fail if the committed blst/ differs from upstream commit ${BLST_COMMIT}.
check-vendor: vendor
	@if [ -n "$$(git status --porcelain --ignored -- blst)" ]; then \
		git status --short --ignored -- blst; \
		echo "blst/ does not match BLST ${BLST_VERSION} (commit ${BLST_COMMIT})"; \
		exit 1; \
	fi
