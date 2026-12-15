# ARA 916
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara916-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara916 demo

grafico:
	./bin/ara916 grafico assets/grafico.svg

serve:
	./bin/ara916 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara916 grafico /tmp/ara916-grafico-check.svg
	diff assets/grafico.svg /tmp/ara916-grafico-check.svg
	./bin/ara916 demo > /dev/null

clean:
	rm -f bin/.ara916-bin
