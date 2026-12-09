SHELL			:= /bin/bash
.SHELLFLAGS 	:= -eu -o pipefail -c
.DEFAULT_GOAL	:= build

BIN ?= ft_otp
BUILD_DIR ?= ./bin
TARGET ?= $(addprefix $(BUILD_DIR)/, $(BIN))
MAIN ?= ft_otp.go

GO ?= go
BUILD ?= $(GO) build
RUN ?= $(GO) run

.PHONY: tidy
tidy:
	@$(GO) mod verify
	@$(GO) mod tidy --diff

.PHONY: build
build: $(MAIN) tidy | $(BUILD_DIR)
	$(BUILD) -o $(TARGET) $(notdir $<)

.PHONY: run
run: build
	$(RUN) $(MAIN)

.PHONY: test
test: tidy
	$(GO) test -v ./...

$(BUILD_DIR):
	mkdir -pv $(BUILD_DIR)

# ~ Containerización ~
IMAGE ?= 42otp
.PHONY: deploy image
image:
	docker inspect $(IMAGE) >/dev/null 2>&1 || docker build --no-cache -t $(IMAGE) .

deploy: image
	docker run --rm -it --entrypoint "/bin/bash" $(IMAGE)
# ~

.PHONY: clean
clean:
	@rm -rfv $(TARGET)

.DEFAULT:
	@echo "$(MAKECMDGOALS): unknown rule"
	@echo "usage:"
	@echo ""
	@echo "build:	Generate ft_otp binary"
	@echo "run:		Run ft_otp"
	@echo "clean:	Remove binary"
	@echo "deploy:	Run containerized app"
	@exit 1