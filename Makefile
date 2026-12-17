.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1172-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1172 demo
grafico:
	./bin/ara1172 grafico assets/grafico.svg
serve:
	./bin/ara1172 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1172 grafico /tmp/ara1172-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1172-grafico-check.svg
	./bin/ara1172 demo > /dev/null
	./bin/ara1172 diary exemplo/diario.json > /dev/null
clean:
	rm -f bin/.ara1172-bin
