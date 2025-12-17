.PHONY: build clean run

build:
	go build -o model-off ./cmd/model-off

clean:
	rm -f model-off

run: build
	./model-off
