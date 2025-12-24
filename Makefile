.PHONY: build test run clean

build:
	cd plugin-hello && go build -o ../build/plugins/hello-plugin main.go
	cd host && go build -o ../build/host main.go

run:
	cd build && ./host

clean:
	rm -rf build/*