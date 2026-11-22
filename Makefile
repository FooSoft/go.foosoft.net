.PHONY: clean build rebuild

all: build

clean:
	rm -rf build

build:
	go run . --source_url https://go.foosoft.net/ --target_url https://github.com/FooSoft/

rebuild: clean build
