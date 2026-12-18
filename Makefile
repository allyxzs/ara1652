.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1652-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1652 demo
grafico:
	./bin/ara1652 grafico assets/grafico.svg
serve:
	./bin/ara1652 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1652 grafico .check-grafico.svg
	diff assets/grafico.svg .check-grafico.svg
	rm -f .check-grafico.svg
	./bin/ara1652 demo > /dev/null
	./bin/ara1652 analyze exemplo/cristal.json > /dev/null
clean:
	rm -rf target __pycache__ node_modules bin/.ara1652-bin .check-grafico.svg
	find . -name __pycache__ -type d -prune -exec rm -rf {} + 2>/dev/null || true
