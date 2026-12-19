# ---------- basic ----------

OUT := bin
GOEXE := $(shell go env GOEXE)

# ---------- duplicate ----------
DUPLICATE_NAME := duplicate
DUPLICATE_BIN := $(OUT)/$(DUPLICATE_NAME)$(GOEXE)
DUPLICATE_PKG := ./cmd/duplicate

DUPLICATE_SRC := cmd/duplicate/main.go
DUPLICATE_SRC += $(wildcard pkg/**/*.go)
DUPLICATE_SRC += $(wildcard internal/**/*.go)

# ---------- tree ----------
TREE_NAME := tree
TREE_BIN := $(OUT)/$(TREE_NAME)$(GOEXE)
TREE_PKG := ./cmd/tree

TREE_SRC := cmd/tree/main.go
TREE_SRC += $(wildcard pkg/**/*.go)
TREE_SRC += $(wildcard internal/**/*.go)

# ---------- phony ----------

.PHONY: all build

all: build

# ---------- build ----------

build: $(DUPLICATE_BIN) $(TREE_BIN)

$(OUT):
	mkdir $(OUT)

$(DUPLICATE_BIN): $(OUT) $(DUPLICATE_SRC)
	go build -o $@ $(DUPLICATE_PKG)

$(TREE_BIN): $(OUT) $(TREE_SRC)
	go build -o $@ $(TREE_PKG)