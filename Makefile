.PHONY: clean build rebuild deploy

export ARCHIVE=build.tar.gz

all: build

clean:
	rm -rf build
	rm -f $$ARCHIVE

build:
	go run . --source_url https://go.foosoft.net/ --target_url https://git.sr.ht/~foosoft/
	tar -czf $$ARCHIVE -C build .

rebuild: clean build

deploy: rebuild
	hut pages publish -d go.foosoft.net $$ARCHIVE
