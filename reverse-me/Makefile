URL ?= https://cdn.intra.42.fr/document/document/53610/binary.tgz
BIN_TAR ?= binary.tgz
BIN ?= $(basename $(BIN_TAR))

RM := rm -rfv

.DEFAULT: get
.INTERMEDIATE: $(BIN_TAR)

include ./.config/deploy.mk

$(BIN_TAR): cookies.txt
	wget $(URL) -O $(BIN_TAR) --load-cookies cookies.txt

$(BIN): $(BIN_TAR)
	tar -xf $(BIN_TAR)

.PHONY: get
get: $(BIN)

cookies.txt:
	$(error "Vas a necesitar un archivo 'cookies.txt' para acceder al cdn de la intra.")

.PHONY: clean
clean:
	$(RM) $(BIN_TAR) $(BIN)
