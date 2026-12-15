export app=extract-ip-ranges
export majorVersion=0
export minorVersion=1

export arch=$(shell uname)-$(shell uname -m)
export gittip=$(shell git log --format='%h' -n 1)
export subver=$(shell hostname)_on_$(shell date -u '+%Y-%m-%d_%I:%M:%S%p')
export patchVersion=$(shell git log --format='%h' | wc -l)
export ver=$(majorVersion).$(minorVersion).$(patchVersion).$(gittip)-$(arch)


clean:
	rm -f build/$(app)

deps:
	go mod download
	go mod verify
	go mod tidy

build: clean deps
	CGO_ENABLED=0 go build -ldflags "-w -s -X main.Subversion=$(subver) -X main.Version=$(ver)" -o build/$(app) main.go
	./build/$(app) --version

gb:
	go run main.go --6 --country=GB --output=gb_6.xml
	go run main.go --country=GB --output=gb_4.xml

.PHONY: build
