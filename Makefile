.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1648-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1648 demo
grafico:
	./bin/ara1648 grafico assets/grafico.svg
serve:
	./bin/ara1648 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1648 grafico /tmp/ara1648-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1648-grafico-check.svg
	./bin/ara1648 demo > /dev/null
	./bin/ara1648 plan exemplo/experimento.json > /dev/null
clean:
	rm -f bin/.ara1648-bin
