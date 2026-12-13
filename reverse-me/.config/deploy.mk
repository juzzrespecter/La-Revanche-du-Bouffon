IMAGE ?= radare2-local
WORKSPACE_FOLDER ?= ./binary
TARGET ?= level1

strip_traversal = $(patsubst /%,%,$(abspath /$(1)))

.PHONY: image
image:
	docker inspect $(IMAGE) >/dev/null 2>&1 || docker build -t $(IMAGE) . --no-cache

.PHONY: deploy
deploy: image
	docker run --rm \
		-v $(call strip_traversal,$(WORKSPACE_FOLDER)):/tmp/sandbox \
		-it \
		$(IMAGE)