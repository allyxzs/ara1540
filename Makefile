.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1540-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1540 demo
grafico:
	./bin/ara1540 grafico assets/grafico.svg
serve:
	./bin/ara1540 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1540 grafico /tmp/ara1540-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1540-grafico-check.svg
	./bin/ara1540 demo > /dev/null
	./bin/ara1540 analyze exemplo/input.json > /dev/null
clean:
	rm -f bin/.ara1540-bin
