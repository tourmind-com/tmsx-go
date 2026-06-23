# tmsx-go — spec consumption, build, tests.
# Driven by .github/workflows/consume-spec.yml; also usable locally.

SPEC         ?= spec/tmsx-hotel-spec.yaml
SPEC_VERSION ?= $(shell cat .spec-version 2>/dev/null || echo 0.0.0)

.PHONY: regenerate test integration-test

# The Go SDK is hand-written (hotel/, auth.go, client.go, errors.go) — it is NOT
# generated from the spec. Consuming a new spec records the version and rebuilds;
# new spec fields/operations are added to the typed structs by hand. PRs from
# consume-spec are therefore usually no-op except for the version bump.
regenerate:
	@echo "$(SPEC_VERSION)" > .spec-version
	go build ./...

test:
	go vet ./...
	go test ./...

# No Go sandbox harness yet — the canonical harness is tmsx-python's tmsx-test-runner.
integration-test:
	@echo "no Go sandbox integration harness yet (canonical harness lives in tmsx-python) — skipping no-op"
