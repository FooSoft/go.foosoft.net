.PHONY: clean build rebuild deploy

export ARCHIVE=build.tar.gz

all: build

clean:
	rm -rf build
	rm -f $$ARCHIVE

build:
	go run . .
	tar -czf $$ARCHIVE -C build .

rebuild: clean build

deploy: rebuild
	hut pages publish -d go.foosoft.net $$ARCHIVE
