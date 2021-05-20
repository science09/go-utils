.PHONY: all build clean

all: build

build: filestore filedelete filemove filecopy filemkdir fileget

filestore:
	go build -v test_store.go

filedelete:
	go build -v test_delete.go

filemove:
	go build -v test_move.go

filecopy:
	go build -v test_copy.go

fileget:
	go build -v test_get.go

filemkdir:
	go build -v test_mkdir.go

clean:
	rm -rf test_store test_delete test_move test_copy test_mkdir test_get