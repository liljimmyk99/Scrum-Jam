.PHONY: check run scan
# The PR checks, locally. CI (.github/workflows/ci.yml) runs the same steps.
check:
	go vet ./...
	go test ./...

run:
	go run ./cmd/scrumjam

scan:
	go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...
