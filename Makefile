# >>> layrz-deploy
# Managed by `layrz-deploy ci`. Do not edit between these markers: the block is rewritten on every run.
.PHONY: ci self-update update-ci

ci: ## Regenerate the CI workflows
	layrz-deploy ci go-package --version go-1.27.5 --visibility public --coverage 90

self-update: ## Update layrz-deploy to the latest version
	layrz-deploy update

update-ci: ## Regenerate the CI workflows (alias of ci)
	layrz-deploy ci go-package --version go-1.27.5 --visibility public --coverage 90
# <<< layrz-deploy

.PHONY: test cover lint fuzz

test: ## Run the tests with the race detector
	go test -race ./...

cover: ## Run the tests with coverage and fail below 90%
	go test -race -covermode=atomic -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tee coverage.txt
	@awk '/^total:/ { sub("%","",$$3); if ($$3+0 < 90) { print "coverage below 90%"; exit 1 } }' coverage.txt

lint: ## Run golangci-lint
	golangci-lint run ./...

fuzz: ## Fuzz Decode for 30 seconds
	go test -run='^$$' -fuzz=FuzzDecode -fuzztime=30s .
