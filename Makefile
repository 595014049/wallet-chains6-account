GITCOMMIT := $(shell git rev-parse HEAD)
GITDATE := $(shell git show -s --format='%ct')

LDFLAGSSTRING +=-X main.GitCommit=$(GITCOMMIT)
LDFLAGSSTRING +=-X main.GitDate=$(GITDATE)
LDFLAGS := -ldflags "$(LDFLAGSSTRING)"


wallet-chains6-account:
	env GO111MODULE=on go build -v $(LDFLAGS) ./cmd/wallet-chains6-account

clean:
	rm wallet-chains6-account

test:
	go test -v ./...

lint:
	golangci-lint run ./...


.PHONY: \
	wallet-chains6-account \
	clean \
	test \
	lint
