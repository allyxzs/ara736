.PHONY: build test demo mutar grafico serve assets check clean

build:
	go build -o bin/.ara736-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara736 demo

mutar:
	./bin/ara736 mutar exemplo/regras.json || test $$? -eq 2

grafico:
	./bin/ara736 grafico assets/grafico.svg

serve:
	./bin/ara736 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara736 grafico /tmp/ara736-grafico-check.svg
	diff assets/grafico.svg /tmp/ara736-grafico-check.svg
	./bin/ara736 demo > /dev/null

clean:
	rm -f bin/.ara736-bin
