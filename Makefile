BLST_VERSION = v0.3.17

build:
	go build

vendor:
	rm -r blst
	git clone https://github.com/supranational/blst.git
	cd blst && git checkout tags/${BLST_VERSION}
	rm -fr blst/.git blst/.github blst/go.mod
	cd blst/bindings && rm -r c# emscripten go java node.js python rust zig
