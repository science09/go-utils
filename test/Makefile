.PHONY: all build clean

all: build

build: filestore filedelete filemove filecopy fileopen filemkdir fileget copydir movedir deldir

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

fileopen:
	go build -v test_open.go

filemkdir:
	go build -v test_mkdir.go

copydir:
	go build -v test_copydir.go

movedir:
	go build -v test_movedir.go

deldir:
	go build -v test_deletedir.go

clean:
	rm -rf test_store test_delete test_move test_copy test_mkdir test_get test_copydir test_movedir test_open test_deletedir