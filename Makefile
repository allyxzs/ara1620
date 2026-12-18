.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1620-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1620 demo
grafico:
	./bin/ara1620 grafico assets/grafico.svg
serve:
	./bin/ara1620 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1620 grafico /tmp/ara1620-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1620-grafico-check.svg
	./bin/ara1620 demo > /dev/null
	./bin/ara1620 analyze exemplo/celula.json > /dev/null
clean:
	rm -f bin/.ara1620-bin
