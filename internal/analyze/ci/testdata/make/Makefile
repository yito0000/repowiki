# ビルドの手順
BINARY := repowiki
GOFLAGS ?= -trimpath

.PHONY: all build generate test

all: build test

build: generate
	go build $(GOFLAGS) -o bin/$(BINARY) ./cmd/repowiki

generate:
	go generate ./...

test: ; go test ./...

$(BINARY)-linux: build
	GOOS=linux go build -o $@ ./cmd/repowiki

%.o: %.c
	cc -c $<

dist: build | bin
	tar czf dist.tgz \
	  bin/

bin:
	mkdir -p bin
