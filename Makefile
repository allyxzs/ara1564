.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1564-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1564 demo
grafico:
	./bin/ara1564 grafico assets/grafico.svg
serve:
	./bin/ara1564 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1564 grafico /tmp/ara1564-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1564-grafico-check.svg
	./bin/ara1564 demo > /dev/null
	./bin/ara1564 guide exemplo/obras.json > /dev/null
clean:
	rm -f bin/.ara1564-bin
