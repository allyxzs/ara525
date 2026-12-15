.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara525-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara525 demo

grafico:
	./bin/ara525 grafico assets/grafico.svg

serve:
	./bin/ara525 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara525 grafico /tmp/ara525-grafico-check.svg
	diff assets/grafico.svg /tmp/ara525-grafico-check.svg
	./bin/ara525 demo > /dev/null

clean:
	rm -f bin/.ara525-bin
