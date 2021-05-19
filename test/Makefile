.PHONY: all build clean

all: build

build: filestore filedelete filemove filecopy

filestore:
	go build -v test_store.go

filedelete:
	go build -v test_delete.go

filemove:
	go build -v test_move.go

filecopy:
	go build -v test_copy.go

clean:
	rm -rf test_store test_delete test_move test_copy