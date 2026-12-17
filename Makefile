.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1132-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1132 demo
grafico:
	./bin/ara1132 grafico assets/grafico.svg
serve:
	./bin/ara1132 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1132 grafico /tmp/ara1132-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1132-grafico-check.svg
	./bin/ara1132 demo > /dev/null
	./bin/ara1132 analyze exemplo/registros.json > /dev/null
clean:
	rm -f bin/.ara1132-bin
